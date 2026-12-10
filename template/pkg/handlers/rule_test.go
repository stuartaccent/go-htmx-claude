package handlers

import (
	"regexp"
	"strings"
	"testing"
)

var (
	ruleHrefRe = regexp.MustCompile(`href="([^"]*)"`)
	ruleIDRe   = regexp.MustCompile(`id="([^"]*)"`)
	ruleTagRe  = regexp.MustCompile(`<strong>(\[[^<]*\])</strong>`)
)

// TestRuleLinks renders every served rules file and checks each link between
// them lands on a served page and, when it names a heading, that the heading
// exists there.
func TestRuleLinks(t *testing.T) {
	h, err := newRuleHandler(nil)
	if err != nil {
		t.Fatal(err)
	}
	ids := make(map[string]map[string]bool, len(h.files))
	for name, f := range h.files {
		ids[name] = map[string]bool{}
		for _, m := range ruleIDRe.FindAllStringSubmatch(f.html, -1) {
			ids[name][m[1]] = true
		}
	}
	for name, f := range h.files {
		for _, m := range ruleHrefRe.FindAllStringSubmatch(f.html, -1) {
			href := m[1]
			path, frag, _ := strings.Cut(href, "#")
			target := name
			switch {
			case path == "":
			case path == "/rules":
				target = ruleIndex
			case strings.HasPrefix(path, "/rules/"):
				target = strings.TrimPrefix(path, "/rules/")
			case strings.HasSuffix(path, ".md"):
				t.Errorf("%s: link %q wasn't rewritten", name, href)
				continue
			default:
				continue // not a rules link
			}
			if _, ok := h.files[target]; !ok {
				if !ruleHidden[target] {
					t.Errorf("%s: link %q goes to no page", name, href)
				}
				continue
			}
			if frag != "" && !ids[target][frag] {
				t.Errorf("%s: link %q names no heading in %s", name, href, target)
			}
		}
	}
}

// TestRuleTags checks every bold enforcement tag became badges, which a tag
// missing from ruleTagClass wouldn't, and that the Code: lines are gone.
func TestRuleTags(t *testing.T) {
	h, err := newRuleHandler(nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, f := range h.files {
		for _, m := range ruleTagRe.FindAllStringSubmatch(f.html, -1) {
			t.Errorf("%s: tag %s wasn't made a badge", name, m[1])
		}
		if strings.Contains(f.html, "<p>Code:") {
			t.Errorf("%s: Code: line wasn't dropped", name)
		}
	}
	if !strings.Contains(h.files["settings"].html, `<span class="rules-tag rules-tag-seed">Seed</span>`) {
		t.Error("settings: no Seed badge")
	}
}
