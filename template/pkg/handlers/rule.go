package handlers

import (
	"bytes"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"echo.go.dev/pkg/actions"
	"echo.go.dev/pkg/core"
	"echo.go.dev/pkg/middleware"
	"echo.go.dev/pkg/storage/db/dbx"
	"echo.go.dev/pkg/ui/pages"
	"echo.go.dev/support/rules"
	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
	"github.com/yuin/goldmark"
	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// ruleIndex is the file shown at RuleList, without its .md.
const ruleIndex = "README"

// ruleHidden are the files not served, e.g. one listing attacks on the
// system, which doesn't belong on a prod page, even an admin one.
var ruleHidden = map[string]bool{}

// RuleHandler shows the business rules record (support/rules/) to System
// Admins, who can read it in prod without the repo. The files are embedded in
// the binary and rendered once, here, so they always match the deployed code.
type RuleHandler struct {
	app   *core.Application
	files map[string]ruleFile
	nav   []pages.PageUrl
}

type ruleFile struct {
	title string
	html  string
}

func NewRuleHandler(app *core.Application) *RuleHandler {
	h, err := newRuleHandler(app)
	if err != nil {
		panic(err)
	}
	return h
}

func newRuleHandler(app *core.Application) (*RuleHandler, error) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(
				util.Prioritized(ruleLinks{}, 100),
				util.Prioritized(ruleTags{}, 100),
				util.Prioritized(ruleCodeLines{}, 100),
			),
		),
	)
	paths, err := fs.Glob(rules.Files, "*.md")
	if err != nil {
		return nil, fmt.Errorf("list rules files: %w", err)
	}
	h := &RuleHandler{app: app, files: make(map[string]ruleFile, len(paths))}
	for _, p := range paths {
		name := strings.TrimSuffix(p, ".md")
		if ruleHidden[name] {
			continue
		}
		src, err := rules.Files.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("read rules file %s: %w", p, err)
		}
		var buf bytes.Buffer
		if err := md.Convert(src, &buf); err != nil {
			return nil, fmt.Errorf("render rules file %s: %w", p, err)
		}
		first, _, _ := bytes.Cut(src, []byte("\n"))
		title := strings.TrimPrefix(string(first), "# ")
		h.files[name] = ruleFile{title: title, html: buf.String()}
		if name != ruleIndex {
			h.nav = append(h.nav, pages.PageUrl{Title: title, Action: actions.RuleDetail, Args: []any{name}})
		}
	}
	return h, nil
}

// List is the README: what each file covers, the tags and the known gaps.
func (h *RuleHandler) List(c *echo.Context) error {
	return h.render(c, ruleIndex)
}

// Detail is one area's rules file, named without its .md.
func (h *RuleHandler) Detail(c *echo.Context) error {
	return h.render(c, c.Param("file"))
}

func (h *RuleHandler) render(c *echo.Context, name string) error {
	f, ok := h.files[name]
	if !ok {
		return echo.ErrNotFound.Wrap(fmt.Errorf("rules file %q", name))
	}
	cc := c.Get("custom_context").(*middleware.CustomContext)
	ctx := c.Request().Context()
	return cc.RenderComponent(
		ctx,
		http.StatusOK,
		pages.Rules(h.getPage(c, f.title), templ.Raw(f.html)),
	)
}

func (h *RuleHandler) getPage(c *echo.Context, title string) pages.Page {
	loggedIn := c.Get("user").(dbx.AuthUser)
	crumb := []pages.PageUrl{
		{Title: "Home", Action: actions.Home},
		{Title: "Business Rules", Action: actions.RuleList},
	}
	nav := pages.PageNav{
		Sections: []pages.PageNavSection{
			{
				Title: "Business Rules",
				Items: append([]pages.PageUrl{{Title: "Overview", Action: actions.RuleList}}, h.nav...),
			},
		},
	}
	return *pages.NewPage(title).
		WithUser(&loggedIn).
		WithBreadcrumb(crumb...).
		WithNavigation(nav)
}

// ruleLinks points the files' links to each other (settings.md#settings) at
// their pages here, and turns links to other repo docs (../plan/x.md), which
// aren't served, into plain text. Links within a page (#logs) are left alone.
type ruleLinks struct{}

func (ruleLinks) Transform(doc *gast.Document, _ text.Reader, _ parser.Context) {
	var unlink []*gast.Link
	_ = gast.Walk(doc, func(n gast.Node, entering bool) (gast.WalkStatus, error) {
		link, ok := n.(*gast.Link)
		if !entering || !ok {
			return gast.WalkContinue, nil
		}
		dest, frag, _ := strings.Cut(string(link.Destination), "#")
		name, ok := strings.CutSuffix(dest, ".md")
		if !ok {
			return gast.WalkContinue, nil
		}
		if strings.Contains(name, "/") {
			unlink = append(unlink, link)
			return gast.WalkSkipChildren, nil
		}
		url := actions.RuleDetail.Reverse(name)
		if name == ruleIndex {
			url = actions.RuleList.Reverse()
		}
		if frag != "" {
			url += "#" + frag
		}
		link.Destination = []byte(url)
		return gast.WalkContinue, nil
	})
	for _, link := range unlink {
		parent := link.Parent()
		for c := link.FirstChild(); c != nil; c = link.FirstChild() {
			parent.InsertBefore(parent, link, c)
		}
		parent.RemoveChild(parent, link)
	}
}

// ruleTagClass is the badge class for each enforcement tag (**[DB]**,
// **[DB]/[App]** …), so a rule's tags read as labels rather than more bold.
var ruleTagClass = map[string]string{
	"DB":           "rules-tag-db",
	"App":          "rules-tag-app",
	"Seed":         "rules-tag-seed",
	"UI":           "rules-tag-ui",
	"Not enforced": "rules-tag-none",
}

// ruleTags turns each bold enforcement tag into badges. Tags in running text
// (the README's "a rule tagged [DB]") are left as they are.
type ruleTags struct{}

func (ruleTags) Transform(doc *gast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	var tags []*gast.Emphasis
	_ = gast.Walk(doc, func(n gast.Node, entering bool) (gast.WalkStatus, error) {
		if em, ok := n.(*gast.Emphasis); ok && entering && em.Level == 2 {
			tags = append(tags, em)
			return gast.WalkSkipChildren, nil
		}
		return gast.WalkContinue, nil
	})
	for _, em := range tags {
		var label strings.Builder
		for c := em.FirstChild(); c != nil; c = c.NextSibling() {
			t, ok := c.(*gast.Text)
			if !ok {
				label.Reset()
				break
			}
			label.Write(t.Segment.Value(src))
		}
		badges, ok := ruleTagBadges(label.String())
		if !ok {
			continue
		}
		s := gast.NewString([]byte(badges))
		s.SetCode(true) // written as is: SetRaw still escapes HTML
		em.Parent().ReplaceChild(em.Parent(), em, s)
	}
}

// ruleTagBadges renders a tag such as "[DB]/[App]" as badges, or reports
// false when it isn't one.
func ruleTagBadges(label string) (string, bool) {
	if label == "" {
		return "", false
	}
	var b strings.Builder
	for tag := range strings.SplitSeq(label, "/") {
		name, ok := strings.CutPrefix(tag, "[")
		if ok {
			name, ok = strings.CutSuffix(name, "]")
		}
		class := ruleTagClass[name]
		if !ok || class == "" {
			return "", false
		}
		fmt.Fprintf(&b, `<span class="rules-tag %s">%s</span>`, class, name)
	}
	return b.String(), true
}

// ruleCodeLines drops the "Code: …" paragraphs, which list repo paths that
// mean nothing without the repo.
type ruleCodeLines struct{}

func (ruleCodeLines) Transform(doc *gast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	var drop []gast.Node
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		p, ok := n.(*gast.Paragraph)
		if !ok {
			continue
		}
		if t, ok := p.FirstChild().(*gast.Text); ok && bytes.HasPrefix(t.Segment.Value(src), []byte("Code:")) {
			drop = append(drop, p)
		}
	}
	for _, n := range drop {
		doc.RemoveChild(doc, n)
	}
}
