#!/bin/sh
# PreToolUse (Bash): before a git commit, catch what the Edit/Write hooks miss
# when files are changed by a script: gofmt, stale _templ.go, stale sqlc output;
# then go vet and staticcheck.
# Looks at staged and unstaged changes, as git add is often in the same command.
jq -r '.tool_input.command // empty' | grep -qE 'git( -C [^ ]+)? commit' || exit 0
cd "$CLAUDE_PROJECT_DIR" || exit 0

all=$(git diff --name-only HEAD; git ls-files -o --exclude-standard)
present=$(git diff --name-only --diff-filter=d HEAD; git ls-files -o --exclude-standard)
bad=0

# No file here has a space in its name; the loops rely on it.
for file in $(echo "$present" | grep '\.go$'); do
	if [ -n "$(gofmt -l "$file" 2>&1)" ]; then
		echo "$file isn't gofmt-clean. Run gofmt -w on it." >&2
		bad=2
	fi
done

for file in $(echo "$present" | grep '\.templ$'); do
	out="${file%.templ}_templ.go"
	before=$(cksum "$out" 2>/dev/null)
	log=$(mktemp)
	# from the module the file is in: the project root, or template/ in go-htmx-claude
	dir=$(dirname "$file")
	while [ "$dir" != . ] && [ ! -f "$dir/go.mod" ]; do dir=$(dirname "$dir"); done
	(cd "$dir" && go tool templ generate -f "$CLAUDE_PROJECT_DIR/$file") >"$log" 2>&1 &
	pid=$!
	n=0
	while kill -0 "$pid" 2>/dev/null; do
		if [ "$n" -ge 200 ]; then
			kill "$pid" 2>/dev/null
			echo "templ generate $file didn't finish in 20s; check its imports for an unused package." >&2
			bad=2
			break
		fi
		sleep 0.1
		n=$((n + 1))
	done
	if [ "$n" -lt 200 ]; then
		if ! wait "$pid"; then
			echo "templ generate $file:" >&2
			cat "$log" >&2
			bad=2
		elif [ "$before" != "$(cksum "$out" 2>/dev/null)" ]; then
			echo "$out was stale and has been regenerated. Stage it and commit again." >&2
			bad=2
		fi
	fi
	rm -f "$log"
done

if echo "$all" | grep -qE '(^|/)pkg/storage/db/sqlc/.*\.sql$' && ! echo "$all" | grep -qE '(^|/)pkg/storage/db/dbx/'; then
	echo "pkg/storage/db/sqlc changed but pkg/storage/db/dbx didn't. Run task gen:sqlc." >&2
	bad=2
fi
[ "$bad" -ne 0 ] && exit $bad

# vet and staticcheck in each module with a changed Go or templ file (what GitHub Code Quality's
# Go queries mostly check).
modules=$(echo "$present" | grep -E '\.(go|templ)$' | while read -r file; do
	dir=$(dirname "$file")
	while [ "$dir" != . ] && [ ! -f "$dir/go.mod" ]; do dir=$(dirname "$dir"); done
	echo "$dir"
done | sort -u)
for dir in $modules; do
	for check in "go vet" "go tool staticcheck"; do
		if ! out=$(cd "$dir" && $check ./... 2>&1); then
			echo "$check ./... in $dir:" >&2
			echo "$out" >&2
			bad=2
		fi
	done
done
[ "$bad" -ne 0 ] && exit $bad

# Checks passed: a commit with code in it asks the user about a security review first.
if echo "$all" | grep -qE '\.(go|templ|sql|js)$'; then
	cat <<'EOF'
{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"Security check: run /security-review on this change before committing? Yes commits as is; No stops the commit so Claude can review it first."}}
EOF
fi
exit 0
