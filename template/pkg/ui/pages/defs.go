package pages

import (
	"context"
	"math"
	"strings"

	"echo.go.dev/pkg/actions"
	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/storage/db/dbx"
	"github.com/a-h/templ"
)

type ErrorProps struct {
	Title   string
	Code    int
	Message string
}

type PageUrl struct {
	Title  string
	Action actions.SiteAction
	Args   []any
	// Icon is the sidebar icon, only when the page alone doesn't say which
	// (one list page per type, say): otherwise SidebarIcon picks it from
	// navIcons.
	Icon    string
	Current bool
	// NoBoost opens the link as a whole new page, for a page that isn't
	// ours (an embedded third-party app): htmx's boost would swap it into this one.
	NoBoost bool
	// Show hides the link from a user without this permission. The page
	// itself stays open to them (read-only where they can't edit): this only
	// keeps a menu to what they need.
	Show auth.Permission
}

// linkAttrs are the link's attributes beyond its href.
func (u PageUrl) linkAttrs() templ.Attributes {
	if u.NoBoost {
		return templ.Attributes{"hx-boost": "false"}
	}
	return nil
}

type PageNavSection struct {
	Title string
	Items []PageUrl
}

func (s PageNavSection) GetItems(ctx context.Context) []PageUrl {
	var result []PageUrl
	for _, item := range s.Items {
		if item.Action.Allowed(ctx) && (item.Show == 0 || auth.CtxHasPerm(ctx, item.Show)) {
			result = append(result, item)
		}
	}
	return result
}

type PageNav struct {
	Title    string
	Sections []PageNavSection
}

// GetSections is the nav's sections with only the links the user may
// follow, the current one marked: the longest link that is the request path
// or a parent of it, so a page below a link (an order's line under its
// order) still marks that link.
func (n PageNav) GetSections(ctx context.Context) []PageNavSection {
	path, _ := actions.CtxPath(ctx)
	var sections []PageNavSection
	var current *PageUrl
	longest := -1
	for _, s := range n.Sections {
		items := s.GetItems(ctx)
		for i := range items {
			if l := items[i].matchLen(ctx, path); l > longest {
				current, longest = &items[i], l
			}
		}
		sections = append(sections, PageNavSection{Title: s.Title, Items: items})
	}
	if current != nil {
		current.Current = true
	}
	return sections
}

// matchLen is how much of path the link covers: its length when it is path
// or a parent of it, -1 when it isn't, the most when Current is already set.
func (u PageUrl) matchLen(ctx context.Context, path string) int {
	if u.Current {
		return math.MaxInt
	}
	target := string(u.Action.SafeURL(ctx, u.Args...))
	if path == target || strings.HasPrefix(path, target+"/") {
		return len(target)
	}
	return -1
}

type PageUser struct {
	Name  string
	Email string
}

type Page struct {
	Title       string
	User        PageUser
	HeaderIntro templ.Component
	Breadcrumb  []PageUrl
	Navigation  PageNav
}

func NewPage(title string) *Page {
	return &Page{Title: title}
}

func (p *Page) WithHeaderIntro(c templ.Component) *Page {
	p.HeaderIntro = c
	return p
}

func (p *Page) WithBreadcrumb(urls ...PageUrl) *Page {
	p.Breadcrumb = urls
	return p
}

func (p *Page) WithNavigation(nav PageNav) *Page {
	p.Navigation = nav
	return p
}

func (p *Page) WithUser(user *dbx.AuthUser) *Page {
	p.User = PageUser{
		Name:  user.Name,
		Email: user.Email,
	}
	return p
}

// navIconFallback is the icon of a link with none in navIcons: a small dot,
// so a missing icon shows rather than leaving a blank.
const navIconFallback = "dot"

// SidebarIcon is the link's lucide icon in the sidebar: its own Icon, else
// its page's (navIcons, nav_icons.go), else navIconFallback.
func (u PageUrl) SidebarIcon() string {
	if u.Icon != "" {
		return u.Icon
	}
	if icon, ok := navIcons[u.Action.Path]; ok {
		return icon
	}
	return navIconFallback
}
