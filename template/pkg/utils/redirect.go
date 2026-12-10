package utils

import "strings"

// SafeNextPath validates a candidate "return to" path captured from a request,
// rejecting anything that isn't a same-origin relative path (guards against
// open-redirect tricks like "//evil.com" or "/\evil.com") or that points back
// into the auth flow itself. Control characters are refused outright: browsers
// strip tabs and newlines from a URL, so "/\t/evil.com" would land on
// "//evil.com".
func SafeNextPath(path string) (string, bool) {
	if path == "" || path[0] != '/' {
		return "", false
	}
	if strings.ContainsFunc(path, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return "", false
	}
	if strings.HasPrefix(path, "//") || strings.HasPrefix(path, "/\\") {
		return "", false
	}
	if strings.HasPrefix(path, "/auth/") {
		return "", false
	}
	return path, true
}
