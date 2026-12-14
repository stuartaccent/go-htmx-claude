#!/bin/sh
# PostToolUse (Edit|Write|MultiEdit): gofmt an edited .go file, regenerate an
# edited .templ file's _templ.go. A failure is fed back to Claude (exit 2).
#
# No templ fmt here: it hangs with no output when a .templ imports a package
# it doesn't use. templ generate is given a time limit for the same reason.
# Only in a go-htmx-claude project (.go-htmx-claude) or in go-htmx-claude itself, so a
# plugin enabled for every folder leaves other repos alone.
[ -f "$CLAUDE_PROJECT_DIR/.go-htmx-claude" ] || [ -f "$CLAUDE_PROJECT_DIR/plugin/scripts/go-htmx-claude" ] || exit 0
file=$(jq -r '.tool_input.file_path // empty')
[ -f "$file" ] || exit 0

case "$file" in
*_templ.go) exit 0 ;;
*.go)
	if ! out=$(gofmt -w "$file" 2>&1); then
		echo "gofmt $file: $out" >&2
		exit 2
	fi
	;;
*.templ)
	# templ runs from the module the file is in: the project root, or
	# template/ when the project is go-htmx-claude itself.
	dir=$(dirname "$file")
	while [ "$dir" != / ] && [ ! -f "$dir/go.mod" ]; do dir=$(dirname "$dir"); done
	cd "$dir" || exit 0
	log=$(mktemp)
	go tool templ generate -f "$file" >"$log" 2>&1 &
	pid=$!
	n=0
	while kill -0 "$pid" 2>/dev/null; do
		if [ "$n" -ge 40 ]; then
			kill "$pid" 2>/dev/null
			rm -f "$log"
			echo "templ generate $file didn't finish in 20s; check its imports for an unused package." >&2
			exit 2
		fi
		sleep 0.5
		n=$((n + 1))
	done
	wait "$pid"
	status=$?
	if [ "$status" -ne 0 ]; then
		echo "templ generate $file:" >&2
		cat "$log" >&2
		rm -f "$log"
		exit 2
	fi
	rm -f "$log"
	;;
esac
exit 0
