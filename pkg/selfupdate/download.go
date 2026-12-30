package selfupdate

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"OpsVault/pkg/logger"
)

const probeBytes = 64 << 10

type downloadPolicy struct {
	probeTimeout      time.Duration
	window            time.Duration
	minBytesPerSecond int64
}

func (u *Updater) downloadAndReplace(tag, exePath string) error {
	dir, err := os.MkdirTemp(filepath.Dir(exePath), ".opsvault-upgrade-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	base := fmt.Sprintf("https://github.com/%s/releases/download/%s/", u.opts.Repo, tag)
	binary := u.AssetFileName()
	archive, member := u.archiveNames(tag)
	checksums, err := u.fetchChecksums(base, archive, binary)
	if err != nil {
		return err
	}

	tmp := filepath.Join(dir, "binary")
	if ParseChecksumForAsset(archive, checksums) == "" {
		err = u.downloadAsset(base, binary, tmp, checksums)
	} else {
		packed := filepath.Join(dir, "archive")
		err = u.downloadAsset(base, archive, packed, checksums)
		if err == nil {
			err = extractBinary(packed, member, tmp)
		}
		if ParseChecksumForAsset(binary, checksums) != "" {
			if err == nil {
				err = VerifyFileChecksum(tmp, binary, checksums)
			}
			if err != nil {
				logger.Warnf("Cannot use %s (%v), trying standalone binary", archive, err)
				err = u.downloadAsset(base, binary, tmp, checksums)
			}
		}
	}
	if err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0755); err != nil {
		return fmt.Errorf("chmod new binary: %w", err)
	}
	return AtomicReplaceBinary(exePath, tmp)
}

type sample struct {
	url  string
	data []byte
}

func (u *Updater) get(ctx context.Context, url string, probe bool) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "OpsVault-SelfUpdater/1.0")
	req.Header.Set("Accept-Encoding", "identity")
	if probe {
		req.Header.Set("Range", fmt.Sprintf("bytes=0-%d", probeBytes-1))
	}
	resp, err := u.opts.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK && !(probe && resp.StatusCode == http.StatusPartialContent) {
		resp.Body.Close()
		// Some mirrors allow a plain GET but reject Range requests.
		if probe {
			switch resp.StatusCode {
			case http.StatusBadRequest, http.StatusForbidden, http.StatusMethodNotAllowed,
				http.StatusRequestedRangeNotSatisfiable, http.StatusNotImplemented:
				return u.get(ctx, url, false)
			}
		}
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}
	return resp, nil
}

// Race equal-sized samples, including connection time. Only successful probes
// enter the queue, so a slow transfer can tell if a backup is actually ready.
func (u *Updater) samples(ctx context.Context, urls []string, probe bool) <-chan sample {
	results := make(chan sample, len(urls))
	pending := make(chan string, len(urls))
	for _, url := range urls {
		pending <- url
	}
	close(pending)
	var wg sync.WaitGroup
	for range min(6, len(urls)) {
		wg.Go(func() {
			for url := range pending {
				if ctx.Err() != nil {
					return
				}
				data, err := u.sample(ctx, url, probe)
				if err != nil {
					logger.Debugf("Skipping %s: %v", url, err)
					continue
				}
				results <- sample{url, data}
			}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}

func (u *Updater) sample(parent context.Context, url string, probe bool) ([]byte, error) {
	ctx, cancel := context.WithTimeout(parent, u.policy.probeTimeout)
	defer cancel()
	started := time.Now()
	resp, err := u.get(ctx, url, probe)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	// A 200 response can be the whole archive when a proxy ignores Range.
	data, err := io.ReadAll(io.LimitReader(resp.Body, probeBytes))
	if len(data) == 0 {
		return nil, io.ErrUnexpectedEOF
	}
	if err != nil && !(probe && ctx.Err() == context.DeadlineExceeded) {
		return nil, err
	}
	if probe {
		logger.Debugf("Probe %s: %.1f KiB/s", url, float64(len(data))/1024/time.Since(started).Seconds())
		return nil, nil
	}
	return data, nil
}

func (u *Updater) fetchChecksums(base, archive, binary string) (string, error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	urls := u.buildCandidateURLs(base + "checksums.txt")
	received := false
	for s := range u.samples(ctx, urls, false) {
		received = true
		data := string(s.data)
		if ParseChecksumForAsset(archive, data) != "" || ParseChecksumForAsset(binary, data) != "" {
			return data, nil
		}
	}
	if !received {
		// Retain the standalone updater's behavior for releases without a manifest.
		logger.Warnf("Could not download checksums.txt, using standalone binary without SHA256 verification")
		return "", nil
	}
	return "", fmt.Errorf("no usable checksums.txt for %s or %s", archive, binary)
}

func (u *Updater) downloadAsset(base, name, dst, checksums string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	urls := u.buildCandidateURLs(base + name)
	logger.Infof("Downloading %s (testing %d sources)...", name, len(urls))
	results := u.samples(ctx, urls, true)
	lastErr := fmt.Errorf("no reachable source")
	for s := range results {
		lastErr = u.downloadFrom(ctx, s.url, name, dst, checksums, results)
		if lastErr == nil {
			return nil
		}
		logger.Warnf("Download from %s failed: %v", s.url, lastErr)
	}
	return fmt.Errorf("download %s: %w", name, lastErr)
}

func (u *Updater) downloadFrom(parent context.Context, url, name, dst, checksums string, backups <-chan sample) error {
	logger.Debugf("Attempting download from %s", url)
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	var received atomic.Int64
	go u.watchSpeed(ctx, cancel, &received, backups)

	resp, err := u.get(ctx, url, false)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	var pw *progressWriter
	if u.opts.OnProgress != nil {
		pw = newProgressWriter(resp.ContentLength, u.opts.OnProgress)
	}
	reader := io.TeeReader(resp.Body, byteCounter{&received, pw})
	n, err := io.Copy(f, io.LimitReader(reader, maxBinaryBytes+1))
	closeErr := f.Close()
	if err != nil {
		if cause := context.Cause(ctx); cause != nil {
			return cause
		}
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if n == 0 || n > maxBinaryBytes {
		return fmt.Errorf("invalid download size: %d", n)
	}
	if checksums != "" {
		if err := VerifyFileChecksum(dst, name, checksums); err != nil {
			return fmt.Errorf("checksum verification failed: %w", err)
		}
	}
	if pw != nil {
		pw.Finish()
	}
	if checksums != "" {
		logger.Infof("SHA256 checksum verified for %s", name)
	}
	return nil
}

type byteCounter struct {
	bytes    *atomic.Int64
	progress *progressWriter
}

func (w byteCounter) Write(p []byte) (int, error) {
	w.bytes.Add(int64(len(p)))
	if w.progress != nil {
		return w.progress.Write(p)
	}
	return len(p), nil
}

// Cancel the request itself so even a blocked HTTP read can be interrupted.
func (u *Updater) watchSpeed(ctx context.Context, cancel context.CancelCauseFunc, received *atomic.Int64, backups <-chan sample) {
	ticker := time.NewTicker(u.policy.window)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			n := received.Swap(0)
			if n == 0 || (len(backups) > 0 && float64(n) < float64(u.policy.minBytesPerSecond)*u.policy.window.Seconds()) {
				cancel(fmt.Errorf("download too slow (%d bytes in %s)", n, u.policy.window))
				return
			}
		}
	}
}
