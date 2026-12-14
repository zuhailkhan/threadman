#!/bin/sh
# Removes a threadman that install.sh installed, on Linux and macOS.
#
#   curl -fsSL https://raw.githubusercontent.com/zuhailkhan/threadman/master/uninstall.sh | sh
#
# It takes threadman's hooks out of Claude Code, OpenCode and pi, then deletes
# the binary. Your conversation database and settings are kept unless you ask
# for them to go.
#
# Environment:
#   THREADMAN_INSTALL_DIR  where threadman was installed (default: ~/.local/bin)
#   THREADMAN_PURGE=1      also delete the database, backups and settings
#
# On Windows, use uninstall.ps1 instead.
set -eu

fail() {
	echo "uninstall: $*" >&2
	exit 1
}

# Everything runs from main, called on the last line, so a download that is
# cut off part-way runs nothing.
main() {
	[ -n "${HOME:-}" ] || fail "HOME is not set"
	dir="${THREADMAN_INSTALL_DIR:-$HOME/.local/bin}"
	bin="$dir/threadman"
	data="$HOME/.local/share/threadman"
	config="$HOME/.config/threadman"

	if [ ! -e "$bin" ]; then
		echo "uninstall: threadman is not installed in $dir" >&2
		other=$(command -v threadman 2>/dev/null || true)
		if [ -n "$other" ]; then
			echo "There is one at $other. If install.sh put it there, run this again with" >&2
			echo "THREADMAN_INSTALL_DIR set to its folder. Otherwise remove it the way it was" >&2
			echo "installed, after running: threadman setup-hooks --remove" >&2
		fi
		exit 1
	fi

	# The hooks go first, while there is still a threadman to remove them:
	# left in place, each tool would keep calling a command that is gone.
	if out=$("$bin" setup-hooks --remove 2>&1); then
		echo "Removed threadman's hooks from Claude Code, OpenCode and pi"
	else
		case "$out" in
		*"unknown flag"*) echo "This version of threadman can't remove its own hooks." ;;
		*)
			echo "threadman could not remove its hooks:"
			printf '%s\n' "$out"
			;;
		esac
		echo "If you ran 'threadman setup-hooks', or turned on live updates in the app, remove them by hand:"
		echo "  - the 'threadman ingest' entry under hooks > Stop in ~/.claude/settings.json"
		echo "  - ~/.config/opencode/plugins/threadman.ts, and its line in ~/.config/opencode/opencode.json"
		echo "  - ~/.pi/agent/extensions/threadman.ts"
	fi

	if [ "${THREADMAN_PURGE:-}" = 1 ]; then
		# Also takes an API key out of the system keyring, if one was stored.
		"$bin" llm clear >/dev/null 2>&1 || true
		rm -rf "$data" "$config"
		echo "Deleted the conversation database, backups and settings"
	fi

	rm -f "$bin" "$dir/threadman.new"
	echo "Removed $bin"

	if [ "${THREADMAN_PURGE:-}" != 1 ]; then
		kept=""
		[ -e "$data" ] && kept="$kept $data"
		[ -e "$config" ] && kept="$kept $config"
		if [ -n "$kept" ]; then
			echo
			echo "Kept your conversation database and settings:"
			for k in $kept; do echo "  $k"; done
			echo "Delete those folders to remove them too. An API key you stored with threadman is"
			echo "still in the system keyring, under the name threadman."
		fi
	fi
}

main "$@"
