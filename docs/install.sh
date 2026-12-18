#!/bin/sh
# Install the kiln CLI from GitHub Releases.
#
# Usage:
#   curl -fsSL https://pavelsimo.github.io/kiln/install.sh | sh
#
# Optional environment variables:
#   KILN_INSTALL_DIR  Destination directory (default: ~/.local/bin)
#   KILN_VERSION      Release version to install, e.g. 0.1.0 or v0.1.0 (default: latest)

set -eu

TMPDIR_WORK=""
STAGED_BIN=""

cleanup() {
  if [ -n "$STAGED_BIN" ] && [ -e "$STAGED_BIN" ]; then
    rm -f "$STAGED_BIN"
  fi
  if [ -n "$TMPDIR_WORK" ] && [ -d "$TMPDIR_WORK" ]; then
    rm -rf "$TMPDIR_WORK"
  fi
}

trap cleanup EXIT
trap 'cleanup; exit 130' INT
trap 'cleanup; exit 143' TERM

fail() {
  printf 'kiln install: %s\n' "$1" >&2
  exit 1
}

detect_os() {
  case "$(uname -s)" in
    Linux) echo "linux" ;;
    Darwin) echo "darwin" ;;
    MINGW* | MSYS* | CYGWIN*)
      fail "this script supports Linux and macOS; on Windows run: winget install pavelsimo.kiln"
      ;;
    *) fail "unsupported operating system: $(uname -s)" ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64 | amd64) echo "amd64" ;;
    aarch64 | arm64) echo "arm64" ;;
    *) fail "unsupported architecture: $(uname -m)" ;;
  esac
}

detect_downloader() {
  if command -v curl >/dev/null 2>&1; then
    echo "curl"
  elif command -v wget >/dev/null 2>&1; then
    echo "wget"
  else
    fail "curl or wget is required to install kiln"
  fi
}

download_file() {
  dl="$1"
  url="$2"
  dest="$3"
  if [ "$dl" = "curl" ]; then
    curl -fsSL -o "$dest" "$url" || fail "failed to download ${url}"
  else
    wget -qO "$dest" "$url" || fail "failed to download ${url}"
  fi
}

sha256_file() {
  file="$1"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$file" | awk '{ print $1 }'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$file" | awk '{ print $1 }'
  elif command -v openssl >/dev/null 2>&1; then
    openssl dgst -sha256 "$file" | awk '{ print $NF }'
  else
    fail "sha256sum, shasum, or openssl is required to verify checksums"
  fi
}

main() {
  os="$(detect_os)"
  arch="$(detect_arch)"
  dl="$(detect_downloader)"
  command -v tar >/dev/null 2>&1 || fail "tar is required to install kiln"

  repo="${KILN_REPO:-pavelsimo/kiln}"
  repo_url="${KILN_REPO_URL:-https://github.com/${repo}}"
  repo_url="${repo_url%/}"

  if [ -n "${KILN_INSTALL_DIR:-}" ]; then
    install_dir="$KILN_INSTALL_DIR"
  else
    [ -n "${HOME:-}" ] || fail "HOME is not set; set KILN_INSTALL_DIR explicitly"
    install_dir="${HOME}/.local/bin"
  fi
  if [ "$install_dir" != "/" ]; then
    install_dir="${install_dir%/}"
  fi

  if [ -n "${KILN_VERSION:-}" ]; then
    case "$KILN_VERSION" in
      v*) tag="$KILN_VERSION" ;;
      *) tag="v${KILN_VERSION}" ;;
    esac
    download_base="${repo_url}/releases/download/${tag}"
  elif [ "$dl" = "curl" ]; then
    final_url="$(curl -fsSLI -o /dev/null -w '%{url_effective}' "${repo_url}/releases/latest")" \
      || fail "failed to resolve latest release from ${repo_url}/releases/latest"
    final_url="${final_url%%\?*}"
    final_url="${final_url%/}"
    tag="${final_url##*/}"
    case "$tag" in
      v*) download_base="${repo_url}/releases/download/${tag}" ;;
      *) fail "could not determine latest release tag from ${final_url}" ;;
    esac
  else
    tag="latest"
    download_base="${repo_url}/releases/latest/download"
  fi

  archive="kiln_${os}_${arch}.tar.gz"
  TMPDIR_WORK="$(mktemp -d)"
  archive_path="${TMPDIR_WORK}/${archive}"
  checksums_path="${TMPDIR_WORK}/checksums.txt"

  printf 'Installing kiln %s (%s/%s)...\n' "$tag" "$os" "$arch"
  download_file "$dl" "${download_base}/checksums.txt" "$checksums_path"
  download_file "$dl" "${download_base}/${archive}" "$archive_path"

  expected="$(awk -v file="$archive" '$2 == file { print $1; exit }' "$checksums_path")"
  [ -n "$expected" ] || fail "checksum for ${archive} not found in checksums.txt"

  actual="$(sha256_file "$archive_path")"
  [ "$actual" = "$expected" ] || fail "checksum mismatch for ${archive} (expected ${expected}, got ${actual})"

  tar -xzf "$archive_path" -C "$TMPDIR_WORK" kiln || fail "failed to extract kiln from ${archive}"
  [ -f "${TMPDIR_WORK}/kiln" ] || fail "archive ${archive} did not contain kiln binary"

  mkdir -p "$install_dir"
  STAGED_BIN="$(mktemp "${install_dir}/.kiln.tmp.XXXXXX")"
  cp "${TMPDIR_WORK}/kiln" "$STAGED_BIN"
  chmod 755 "$STAGED_BIN"
  mv -f "$STAGED_BIN" "${install_dir}/kiln"
  STAGED_BIN=""

  installed_version="$("${install_dir}/kiln" version 2>&1)" \
    || fail "installed ${install_dir}/kiln, but running it failed: ${installed_version}"
  printf 'Installed %s (%s)\n' "${install_dir}/kiln" "$installed_version"

  case ":${PATH:-}:" in
    *":${install_dir}:"*) ;;
    *)
      printf '\n%s is not in your PATH. Add it to your shell profile:\n' "$install_dir"
      printf '  export PATH="%s:$PATH"\n' "$install_dir"
      ;;
  esac
}

main "$@"
