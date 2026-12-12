package app

import (
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// publicPages are the pages search engines may list, in sitemap order. The
// titles are repeated in web/src/app.tsx, which sets them while the visitor
// moves between pages.
var publicPages = []struct{ path, title, description string }{
	{"/", "PostIn.one - Schedule videos for TikTok, Facebook and YouTube", "Preview, schedule and publish your videos to TikTok, Facebook Pages and YouTube from one calendar. Free for creators and businesses."},
	{"/register", "Create a free account - PostIn.one", "Create a free PostIn.one account and schedule videos for your TikTok, Facebook Page and YouTube channels. No payment card needed."},
	{"/login", "Sign in - PostIn.one", "Sign in to PostIn.one to schedule and publish your videos."},
	{"/privacy", "Privacy Policy - PostIn.one", "What PostIn.one stores, who receives it, how it is protected and how to delete it."},
	{"/terms", "Terms of Service - PostIn.one", "The terms for using PostIn.one to schedule and publish videos."},
}

var privatePages = []string{"/forgot", "/reset", "/verify", "/connect", "/app"}

// titleMark is the line of web/index.html that a public page replaces.
const titleMark = "<title>PostIn.one</title>"

// web serves the built frontend, which routes its pages in the browser. base is
// the public address of the site.
func web(dir, base string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	heads := map[string]string{}
	sitemap := `<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n"
	for _, p := range publicPages {
		sitemap += "<url><loc>" + base + p.path + "</loc></url>\n"
		heads[p.path] = fmt.Sprintf(`<title>%[1]s</title>
    <meta name="description" content="%[2]s" />
    <link rel="canonical" href="%[3]s" />
    <meta property="og:site_name" content="PostIn.one" />
    <meta property="og:type" content="website" />
    <meta property="og:title" content="%[1]s" />
    <meta property="og:description" content="%[2]s" />
    <meta property="og:url" content="%[3]s" />
    <meta property="og:image" content="%[4]s/og.png" />
    <meta property="og:image:width" content="1200" />
    <meta property="og:image:height" content="630" />
    <meta name="twitter:card" content="summary_large_image" />`, p.title, p.description, base+p.path, base)
	}
	sitemap += "</urlset>\n"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		switch r.URL.Path {
		case "/robots.txt":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			fmt.Fprintf(w, "User-agent: *\nDisallow:\n\nSitemap: %s/sitemap.xml\n", base)
			return
		case "/sitemap.xml":
			w.Header().Set("Content-Type", "application/xml; charset=utf-8")
			fmt.Fprint(w, sitemap)
			return
		}
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(path.Clean("/"+r.URL.Path))))
		found := err == nil && !info.IsDir()
		// build files carry a hash in their name; the page that names them does not
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			if !found {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		if found {
			files.ServeHTTP(w, r)
			return
		}
		page, err := os.ReadFile(filepath.Join(dir, "index.html"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		head, public := heads[r.URL.Path]
		if !public {
			w.Header().Set("X-Robots-Tag", "noindex")
			if !slices.Contains(privatePages, r.URL.Path) && !strings.HasPrefix(r.URL.Path, "/app/") {
				w.WriteHeader(http.StatusNotFound)
			}
			head = titleMark
		}
		fmt.Fprint(w, strings.Replace(string(page), titleMark, head, 1))
	})
}
