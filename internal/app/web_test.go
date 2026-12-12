package app

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWebPages(t *testing.T) {
	// the real page, so this also fails if the marker the server fills in is lost
	page, err := os.ReadFile("../../web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), page, 0o600)
	os.Mkdir(filepath.Join(dir, "brand"), 0o700)
	handler := web(dir, "https://site.test")

	for _, c := range []struct {
		path    string
		status  int
		noindex bool
		want    []string
	}{
		{"/", 200, false, []string{`<link rel="canonical" href="https://site.test/" />`, `content="https://site.test/og.png"`, "<title>PostIn.one - "}},
		{"/?ref=x", 200, false, []string{`<link rel="canonical" href="https://site.test/" />`}},
		{"/privacy", 200, false, []string{`<link rel="canonical" href="https://site.test/privacy" />`, "<title>Privacy Policy - PostIn.one</title>"}},
		{"/app", 200, true, []string{"<title>PostIn.one</title>"}},
		{"/app/channels?connect=ok", 200, true, nil},
		{"/verify", 200, true, nil},
		{"/connect?connect=ok", 200, true, nil},
		{"/nothing-here", 404, true, []string{`<div id="root">`}},
		{"/apple", 404, true, nil},
		{"/brand", 404, true, nil},
		{"/favicon.ico", 404, true, nil},
		{"/robots.txt", 200, false, []string{"Sitemap: https://site.test/sitemap.xml"}},
		{"/sitemap.xml", 200, false, []string{"<loc>https://site.test/</loc>", "<loc>https://site.test/terms</loc>"}},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", c.path, nil))
		body := w.Body.String()
		if w.Code != c.status || (w.Header().Get("X-Robots-Tag") == "noindex") != c.noindex {
			t.Errorf("%s: status %d, X-Robots-Tag %q", c.path, w.Code, w.Header().Get("X-Robots-Tag"))
		}
		for _, want := range c.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks %s:\n%s", c.path, want, body)
			}
		}
		if n := strings.Count(body, "<title>"); strings.Contains(body, "<html") && n != 1 {
			t.Errorf("%s has %d titles", c.path, n)
		}
		if c.noindex && strings.Contains(body, "canonical") {
			t.Errorf("%s must not name a canonical address", c.path)
		}
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/sitemap.xml", nil))
	if strings.Contains(w.Body.String(), "/app") || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/xml") {
		t.Errorf("sitemap: %s %s", w.Header().Get("Content-Type"), w.Body)
	}
}
