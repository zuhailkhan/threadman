#!/bin/sh
# Installs threadman on Linux and macOS from a GitHub release.
#
#   curl -fsSL https://raw.githubusercontent.com/zuhailkhan/threadman/master/install.sh | sh
#
# Environment:
#   THREADMAN_VERSION      release to install, e.g. v0.3.0 (default: the latest)
#   THREADMAN_INSTALL_DIR  where to put the binary (default: ~/.local/bin)
#
# On Windows, use install.ps1 instead.
set -eu

REPO="zuhailkhan/threadman"

fail() {
	echo "install: $*" >&2
	exit 1
}

need() {
	command -v "$1" >/dev/null 2>&1 || fail "$1 is required but was not found"
}

# Everything runs from main, called on the last line, so a download that is
# cut off part-way runs nothing.
main() {
	need curl
	need tar
	need uname

	case "$(uname -s)" in
	Linux) os=linux ;;
	Darwin) os=darwin ;;
	*) fail "unsupported system $(uname -s): on Windows use install.ps1, otherwise see https://github.com/$REPO#installation" ;;
	esac

	case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) fail "unsupported architecture $(uname -m): see https://github.com/$REPO#installation" ;;
	esac

	version="${THREADMAN_VERSION:-}"
	if [ -z "$version" ]; then
		# /releases/latest redirects to /releases/tag/<version>.
		latest=$(curl -fsSL -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest") ||
			fail "could not reach GitHub to find the latest release"
		version="${latest##*/tag/}"
		case "$version" in
		v[0-9]*) ;;
		*) fail "could not work out the latest release from $latest" ;;
		esac
	fi

	name="threadman_${version}_${os}_${arch}"
	base="https://github.com/$REPO/releases/download/$version"
	dir="${THREADMAN_INSTALL_DIR:-$HOME/.local/bin}"

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT

	echo "Downloading threadman $version for $os/$arch"
	curl -fsSL -o "$tmp/$name.tar.gz" "$base/$name.tar.gz" ||
		fail "could not download $base/$name.tar.gz"
	curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt" ||
		fail "could not download $base/checksums.txt"

	# Plain shell rather than awk or cut, which minimal images can lack.
	want=""
	while read -r sum file; do
		[ "$file" = "$name.tar.gz" ] && want="$sum"
	done <"$tmp/checksums.txt"
	[ -n "$want" ] || fail "$name.tar.gz is not listed in checksums.txt"
	if command -v sha256sum >/dev/null 2>&1; then
		got=$(sha256sum "$tmp/$name.tar.gz")
	elif command -v shasum >/dev/null 2>&1; then
		got=$(shasum -a 256 "$tmp/$name.tar.gz")
	else
		fail "sha256sum or shasum is required to check the download"
	fi
	got="${got%% *}"
	[ "$got" = "$want" ] || fail "checksum mismatch for $name.tar.gz: expected $want, got $got"

	tar -xzf "$tmp/$name.tar.gz" -C "$tmp"
	mkdir -p "$dir"
	# Copy next to the target and rename, so a threadman that is running is
	# replaced in one step.
	cp "$tmp/$name/threadman" "$dir/threadman.new"
	chmod 755 "$dir/threadman.new"
	mv -f "$dir/threadman.new" "$dir/threadman"

	echo "Installed $("$dir/threadman" --version) to $dir/threadman"

	case ":$PATH:" in
	*":$dir:"*) ;;
	*)
		echo
		echo "$dir is not on your PATH. Add this line to your shell profile:"
		echo "  export PATH=\"$dir:\$PATH\""
		;;
	esac
}

main "$@"
