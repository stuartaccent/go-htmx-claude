package static

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"log"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

var (
	//go:embed public/*
	Public embed.FS

	// hashes maps each embedded file to a short hash of its content, so its
	// URL changes whenever the file does and can be cached forever.
	hashes = hashFiles(staticFS())
)

// Route is the static files' route path.
const Route = "/static/:hash/*"

// Router create a new static router.
func Router(e *echo.Echo) {
	// The hash segment is not checked: a page still holding an old URL gets the current file.
	e.GET(Route, echo.StaticDirectoryHandler(staticFS(), true), immutable, middleware.Gzip())
}

// URL returns the versioned URL of a static file, e.g. URL("css/global.css").
// It panics on a file that isn't embedded, so a typo fails on first render.
func URL(name string) string {
	h, ok := hashes[name]
	if !ok {
		panic("static: unknown file " + name)
	}
	return "/static/" + h + "/" + name
}

// immutable lets browsers cache a versioned file without revalidating it.
func immutable(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Response().Header().Set(echo.HeaderCacheControl, "public, max-age=31536000, immutable")
		return next(c)
	}
}

// staticFS returns the static file system.
func staticFS() fs.FS {
	s, err := fs.Sub(Public, "public")
	if err != nil {
		log.Fatalf("Unable to load static files: %v", err)
	}
	return s
}

// hashFiles hashes every file in fsys.
func hashFiles(fsys fs.FS) map[string]string {
	m := map[string]string{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		m[p] = hex.EncodeToString(sum[:4])
		return nil
	})
	if err != nil {
		log.Fatalf("Unable to hash static files: %v", err)
	}
	return m
}
