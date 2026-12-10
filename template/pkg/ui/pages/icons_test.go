package pages

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestIconsRegistered checks every icon the UI names is imported in
// pkg/ui/js/lucide.js (the template's) or icons.js (the app's). The bundle
// only holds the icons it imports, and one it doesn't hold renders as
// nothing, with no error anywhere: a blank button or nav link. Covers each
// literal data-lucide="…" in pkg/ui's templates and every navIcons icon; an
// icon picked at run time (data-lucide={ … }) can't be checked here.
func TestIconsRegistered(t *testing.T) {
	// An import at the start of a line, so the example in icons.js's comment
	// doesn't count.
	imports := regexp.MustCompile(`(?sm)^import \{(.*?)\} from 'lucide'`)
	registered := map[string]bool{}
	for _, file := range []string{"lucide.js", "icons.js"} {
		js, err := os.ReadFile("../js/" + file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range imports.FindAllSubmatch(js, -1) {
			for name := range strings.FieldsFuncSeq(string(m[1]), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' }) {
				registered[name] = true
			}
		}
	}
	if !registered["createIcons"] {
		t.Fatal("no lucide import block in lucide.js")
	}

	used := map[string]string{} // icon -> where
	for _, icon := range navIcons {
		used[icon] = "navIcons"
	}
	used[navIconFallback] = "navIconFallback"
	literal := regexp.MustCompile(`data-lucide="([a-z0-9-]+)"`)
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".templ") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range literal.FindAllSubmatch(src, -1) {
			used[string(m[1])] = path
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	var missing []string
	for icon, where := range used {
		if !registered[pascal(icon)] {
			missing = append(missing, pascal(icon)+" ("+icon+", "+where+")")
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("icons not imported in pkg/ui/js/icons.js or lucide.js (add them to icons.js, then task gen:esbuild):\n%s", strings.Join(missing, "\n"))
	}
}

// pascal is lucide's export name for an icon: "arrow-up-down" is ArrowUpDown.
func pascal(icon string) string {
	var b strings.Builder
	for part := range strings.SplitSeq(icon, "-") {
		if part != "" {
			b.WriteString(strings.ToUpper(part[:1]))
			b.WriteString(part[1:])
		}
	}
	return b.String()
}
