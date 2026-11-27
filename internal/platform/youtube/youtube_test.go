package youtube

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"postin.one/internal/platform"
)

type memory struct{ *bytes.Reader }

func (memory) Close() error { return nil }

var valid = Settings{Title: "Title", Privacy: "private", MadeForKids: "no", Consent: true}

func video() platform.Post {
	return platform.Post{Caption: "text", Settings: []byte(`{"title":"Title","privacy":"unlisted","made_for_kids":"no","consent":true}`),
		Media: platform.Media{Size: 5, Open: func() (platform.File, error) { return memory{bytes.NewReader([]byte("video"))}, nil }}}
}

func TestCheck(t *testing.T) {
	if err := check(valid, "description"); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Settings, *string){
		"no consent":        func(s *Settings, _ *string) { s.Consent = false },
		"no title":          func(s *Settings, _ *string) { s.Title = "  " },
		"long title":        func(s *Settings, _ *string) { s.Title = strings.Repeat("á", 101) },
		"angle in title":    func(s *Settings, _ *string) { s.Title = "a<b" },
		"angle in text":     func(_ *Settings, d *string) { *d = "a>b" },
		"long text (bytes)": func(_ *Settings, d *string) { *d = strings.Repeat("á", 2501) },
		"no privacy":        func(s *Settings, _ *string) { s.Privacy = "" },
		"kids unanswered":   func(s *Settings, _ *string) { s.MadeForKids = "" },
	} {
		s, text := valid, "description"
		change(&s, &text)
		if check(s, text) == nil {
			t.Error(name, "was accepted")
		}
	}
}

func TestResumableUpload(t *testing.T) {
	var received string
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch {
		case r.Header.Get("Authorization") != "Bearer token":
			w.WriteHeader(401)
		case r.Method == http.MethodPost:
			if !strings.Contains(string(body), `"privacyStatus":"unlisted"`) || r.Header.Get("X-Upload-Content-Length") != "5" {
				w.WriteHeader(400)
				return
			}
			w.Header().Set("Location", server.URL+"/session/1")
		case r.Header.Get("Content-Range") == "bytes */5" && received == "":
			w.WriteHeader(308)
		case r.Header.Get("Content-Range") == "bytes */5":
			w.Write([]byte(`{"id":"v","status":{"uploadStatus":"uploaded"}}`))
		default:
			received = string(body)
			w.WriteHeader(201)
		}
	}))
	defer server.Close()
	c := New("id", "secret")
	c.API = server.URL
	ctx := context.Background()
	ref, session, err := c.Start(ctx, "token", video())
	if err != nil {
		t.Fatal(err)
	}
	if status, err := c.Status(ctx, "token", ref); err != nil || status.State != platform.Pending || received != "" {
		t.Fatal("an unfinished session must stay pending", status, err)
	}
	if err := c.Upload(ctx, "token", session, video()); err != nil || received != "video" {
		t.Fatal(err, received)
	}
	if status, err := c.Status(ctx, "token", ref); err != nil || status.State != platform.Published {
		t.Fatal(status, err)
	}
	if c.Upload(ctx, "token", "https://elsewhere.test/session", video()) == nil {
		t.Fatal("sent the token to another host")
	}
}

func TestInvalidGrantMeansRevoked(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(400)
		w.Write([]byte(`{"error":"invalid_grant"}`))
	}))
	defer server.Close()
	c := New("id", "secret")
	c.OAuth = server.URL
	_, err := c.Refresh(context.Background(), "refresh")
	var rejected *platform.Rejected
	if !errors.Is(err, platform.ErrRevoked) || !errors.As(err, &rejected) {
		t.Fatal(err)
	}
	if _, err := c.Exchange(context.Background(), "bad-code", "x"); errors.Is(err, platform.ErrRevoked) {
		t.Fatal("a bad code is not a revocation")
	}
}

func TestUploadStatusNeedsEvidence(t *testing.T) {
	for body, want := range map[string]platform.State{
		`{"status":{"uploadStatus":"uploaded"}}`:  platform.Published,
		`{"status":{"uploadStatus":"processed"}}`: platform.Published,
		`{"status":{"uploadStatus":"deleted"}}`:   platform.Failed,
		`{"status":{"uploadStatus":"rejected"}}`:  platform.Failed,
		`{}`:                                      platform.Pending,
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(body)) }))
		c := New("id", "secret")
		c.API = server.URL
		got, err := c.Status(context.Background(), "token", "5 "+server.URL+"/session")
		server.Close()
		if err != nil || got.State != want {
			t.Error(body, got, err)
		}
	}
}

func TestSessionPolicyIsNotRevocation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(400)
		w.Write([]byte(`{"error":"invalid_grant","error_subtype":"invalid_rapt"}`))
	}))
	defer server.Close()
	c := New("id", "secret")
	c.OAuth = server.URL
	if _, err := c.Refresh(context.Background(), "r"); err == nil || errors.Is(err, platform.ErrRevoked) {
		t.Fatal(err)
	}
}
