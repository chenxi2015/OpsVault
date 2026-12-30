package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"strings"
)

const maxBinaryBytes = 256 << 20

// The release workflow bundles configs and scripts alongside the executable.
// Only copy the exact platform binary to a caller-owned path.
func (u *Updater) archiveNames(tag string) (asset, member string) {
	base := strings.TrimSuffix(u.AssetFileName(), ".exe")
	if u.opts.OS == "windows" {
		return base + "-" + tag + ".zip", base + "/opsvault.exe"
	}
	return base + "-" + tag + ".tar.gz", base + "/opsvault"
}

func extractBinary(archive, member, dst string) error {
	if strings.HasSuffix(member, ".exe") {
		z, err := zip.OpenReader(archive)
		if err != nil {
			return err
		}
		defer z.Close()
		for _, f := range z.File {
			if f.Name != member || !f.Mode().IsRegular() {
				continue
			}
			r, err := f.Open()
			if err != nil {
				return err
			}
			defer r.Close()
			return writeBinary(dst, r)
		}
	} else {
		f, err := os.Open(archive)
		if err != nil {
			return err
		}
		defer f.Close()
		gz, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer gz.Close()
		tr := tar.NewReader(io.LimitReader(gz, maxBinaryBytes+1))
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			if h.Name == member && h.Typeflag == tar.TypeReg {
				return writeBinary(dst, tr)
			}
		}
	}
	return fmt.Errorf("archive missing regular file %s", member)
}

func writeBinary(dst string, src io.Reader) error {
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(src, maxBinaryBytes+1))
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if n == 0 || n > maxBinaryBytes {
		return fmt.Errorf("invalid extracted binary size: %d", n)
	}
	return closeErr
}
