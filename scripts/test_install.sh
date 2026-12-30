#!/usr/bin/env bash
# Offline regression test for the documented bootstrap and release downloads.
set -euo pipefail
cd "$(dirname "$0")/.."
fixture=$(mktemp -d)
trap 'rm -rf "$fixture"' EXIT
export fixture TMPDIR="$fixture/tmp" OPSVAULT_INSTALL_DIR="$fixture/install" OPSVAULT_BIN_DIR="$fixture/bin"
mkdir -p "$TMPDIR" "$fixture/mock" "$fixture/opsvault-linux-amd64"
export PATH="$fixture/mock:$PATH"

sha256() {
  if command -v sha256sum >/dev/null; then sha256sum "$@"; else shasum -a 256 "$@"; fi
}

# Both READMEs must pin the scripts shipped in this checkout.
for doc in README.md README_ZH.md; do
  for script in scripts/install.sh scripts/install.ps1; do
    digest=$(sha256 "$script")
    grep -Fq "${digest%% *}" "$doc" || { echo "Update the $script SHA256 in $doc" >&2; exit 1; }
  done
  sed -n '/^<!-- install-sh:start -->$/,/^<!-- install-sh:end -->$/p' "$doc" |
    sed '/^<!--/d; /^```/d' > "$fixture/$doc.sh"
  grep -Fq '/main/scripts/install.sh' "$fixture/$doc.sh"
done
cmp "$fixture/README.md.sh" "$fixture/README_ZH.md.sh"

cat > "$fixture/mock/uname" <<'SH'
#!/bin/sh
case "$1" in -s) echo Linux ;; -m) echo x86_64 ;; esac
SH
cat > "$fixture/mock/curl" <<'SH'
#!/usr/bin/env bash
set -eu
while [ "$1" != -o ]; do shift; done
dest=$2 url=$3
echo "$url" >> "$fixture/requests"
case "$url" in
  https://github.com/*|https://raw.githubusercontent.com/*) exit 6 ;;
  https://gh-proxy.com/*) echo 'partial' > "$dest"; exit 28 ;;
  https://gh-proxy.org/*) echo '<html>error</html>' > "$dest"; exit 0 ;;
  https://ghproxy.com/*) ;;
  *) exit 22 ;;
esac
case "$url" in
  */scripts/install.sh) cp scripts/install.sh "$dest" ;;
  */checksums.txt) cp "$fixture/checksums.txt" "$dest" ;;
  */v1.2.3/*.tar.gz) [ "$scenario" = archive ] || exit 22; cp "$fixture/${url##*/}" "$dest" ;;
  */v1.2.3/opsvault-linux-amd64) cp "$fixture/binary" "$dest" ;;
  *) exit 22 ;;
esac
SH
chmod +x "$fixture/mock/"*
(
  cd "$fixture"
  cat > binary <<'SH'
#!/bin/sh
echo "$@" >> "$fixture/initialized"
SH
  cp binary opsvault-linux-amd64/opsvault
  tar -czf opsvault-linux-amd64-v1.2.3.tar.gz opsvault-linux-amd64
  sha256 ./*.tar.gz binary | sed 's| \./| |;s/ binary$/ opsvault-linux-amd64/' > checksums.txt
)

export scenario=archive
bash "$fixture/README.md.sh" > "$fixture/log" 2>&1 || { cat "$fixture/log"; exit 1; }
grep -Fq '/latest/download/checksums.txt' "$fixture/requests"
grep -Fq 'SHA256 mismatch' "$fixture/log"
cmp "$fixture/binary" "$OPSVAULT_BIN_DIR/opsvault"
scenario=standalone bash scripts/install.sh --version 1.2.3 >> "$fixture/log" 2>&1
grep -Fq '/download/v1.2.3/checksums.txt' "$fixture/requests"
grep -Fq '/download/v1.2.3/opsvault-linux-amd64' "$fixture/requests"
[ "$(wc -l < "$fixture/initialized")" -eq 2 ]

echo corrupt > "$fixture/binary"
cp "$OPSVAULT_BIN_DIR/opsvault" "$fixture/original"
for scenario in corrupt invalid_manifest; do
  if [ "$scenario" = invalid_manifest ]; then echo 'invalid' > "$fixture/checksums.txt"; fi
  if bash "$fixture/README.md.sh" >> "$fixture/log" 2>&1; then
    echo "Unexpected success for $scenario" >&2
    exit 1
  fi
  cmp "$fixture/original" "$OPSVAULT_BIN_DIR/opsvault"
done
[ "$(wc -l < "$fixture/initialized")" -eq 2 ]
[ -z "$(ls -A "$TMPDIR")" ]
echo "Installer fallback tests passed."
