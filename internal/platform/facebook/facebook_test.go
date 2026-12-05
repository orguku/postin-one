package facebook

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"postin.one/internal/platform"
)

type memory struct{ *bytes.Reader }

func (memory) Close() error { return nil }

const content = "0123456789"

func video(caption string) platform.Post {
	return platform.Post{Caption: caption, Settings: []byte(`{"title":"T"}`), Media: platform.Media{Size: int64(len(content)), Open: func() (platform.File, error) {
		return memory{bytes.NewReader([]byte(content))}, nil
	}}}
}

// fake hands out chunks of four bytes and records what was sent.
type fake struct {
	mu       sync.Mutex
	received string
	finished []string
	fail     func(phase string, calls int) (int, string)
	calls    int
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer page-token" || strings.Contains(r.URL.RawQuery, "page-token") {
		w.WriteHeader(401)
		return
	}
	r.ParseMultipartForm(1 << 20)
	phase := r.FormValue("upload_phase")
	f.calls++
	if f.fail != nil {
		if status, body := f.fail(phase, f.calls); status != 0 {
			w.WriteHeader(status)
			w.Write([]byte(body))
			return
		}
	}
	next := func(at int) string {
		return `"start_offset":"` + strconv.Itoa(at) + `","end_offset":"` + strconv.Itoa(min(at+4, len(content))) + `"`
	}
	switch phase {
	case "start":
		w.Write([]byte(`{"upload_session_id":"s1","video_id":"v1",` + next(0) + `}`))
	case "transfer":
		part, _, err := r.FormFile("video_file_chunk")
		if err != nil {
			w.WriteHeader(400)
			return
		}
		chunk, _ := io.ReadAll(part)
		f.received += string(chunk)
		w.Write([]byte(`{` + next(len(f.received)) + `}`))
	case "finish":
		f.finished = append(f.finished, r.FormValue("description")+"|"+r.FormValue("title")+"|"+r.FormValue("published"))
		w.Write([]byte(`{"success":true}`))
	}
}

func client(t *testing.T, f *fake) *Facebook {
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	c := New("id", "secret")
	c.Graph, c.RetryWait = server.URL, 0
	return c
}

func TestUploadThenFinish(t *testing.T) {
	f := &fake{fail: func(_ string, calls int) (int, string) {
		if calls == 3 { // one temporary error during the transfer
			return 500, `{}`
		}
		return 0, ""
	}}
	c := client(t, f)
	ref, upload, err := c.Start(context.Background(), "page-token", video("hello"))
	if err != nil || ref != "v1" {
		t.Fatal(ref, err)
	}
	if f.received != "" || f.finished != nil {
		t.Fatal("start sent content")
	}
	if err := c.Upload(context.Background(), "page-token", upload, video("hello")); err != nil {
		t.Fatal(err)
	}
	if f.received != content || len(f.finished) != 1 || f.finished[0] != "hello|T|" {
		t.Fatal(f.received, f.finished)
	}
}

// A draft is sent unpublished and is done once Facebook has processed it.
func TestDraft(t *testing.T) {
	f := &fake{}
	c := client(t, f)
	post := video("hi")
	post.Settings = []byte(`{"title":"T","draft":true}`)
	ref, upload, err := c.Start(context.Background(), "page-token", post)
	if err != nil || ref != "v1 draft" {
		t.Fatal(ref, err)
	}
	if err := c.Upload(context.Background(), "page-token", upload, post); err != nil || f.finished[0] != "hi|T|false" {
		t.Fatal(err, f.finished)
	}
	for body, want := range map[string]platform.State{
		`{"status":{"video_status":"processing"}}`:                                          platform.Pending,
		`{"status":{"video_status":"ready","publishing_phase":{"publish_status":"draft"}}}`: platform.Delivered,
		`{"status":{"video_status":"error"}}`:                                               platform.Failed,
	} {
		c := client(t, &fake{fail: func(string, int) (int, string) { return 200, body }})
		if got, err := c.Status(context.Background(), "page-token", ref); err != nil || got.State != want {
			t.Error(body, got, err)
		}
	}
}

// A transfer that does not complete must never reach finish, which publishes.
func TestPartialUploadIsNotPublished(t *testing.T) {
	for name, body := range map[string]string{
		"refused":       `{"error":{"message":"bad file","code":6000}}`,
		"stuck offsets": `{"start_offset":"0","end_offset":"4"}`,
		"ends early":    `{"start_offset":"4","end_offset":"4"}`,
	} {
		f := &fake{fail: func(phase string, _ int) (int, string) {
			if phase == "transfer" {
				return 200, body
			}
			return 0, ""
		}}
		c := client(t, f)
		_, upload, err := c.Start(context.Background(), "page-token", video(""))
		if err != nil {
			t.Fatal(err)
		}
		if c.Upload(context.Background(), "page-token", upload, video("")) == nil || f.finished != nil {
			t.Error(name, "was published", f.finished)
		}
	}
}

func TestStatusAndErrors(t *testing.T) {
	for body, want := range map[string]platform.State{
		`{"status":{"video_status":"processing"}}`:                                                              platform.Pending,
		`{"status":{"video_status":"upload_complete"}}`:                                                         platform.Pending,
		`{"status":{"video_status":"ready","publishing_phase":{"status":"not_started"}}}`:                       platform.Pending,
		`{"status":{"video_status":"ready","publishing_phase":{"status":"complete"}}}`:                          platform.Published,
		`{"status":{"video_status":"ready","publishing_phase":{"status":"completed"}}}`:                         platform.Published,
		`{"status":{"video_status":"ready","publishing_phase":{"publish_status":"published"}}}`:                 platform.Published,
		`{"status":{"video_status":"ready","publishing_phase":{"status":"complete","publish_status":"draft"}}}`: platform.Pending,
		`{"status":{"video_status":"ready"}}`:                                                                   platform.Pending,
		`{"status":{"video_status":"ready","publishing_phase":{"status":"error"}}}`:                             platform.Failed,
		`{"status":{"video_status":"error"}}`:                                                                   platform.Failed,
	} {
		c := client(t, &fake{fail: func(string, int) (int, string) { return 200, body }})
		got, err := c.Status(context.Background(), "page-token", "v1")
		if err != nil || got.State != want {
			t.Error(body, got, err)
		}
	}
	for body, want := range map[string]struct{ rejected, revoked bool }{
		`{"error":{"code":190,"error_subcode":458}}`: {true, true},
		`{"error":{"code":190,"error_subcode":460}}`: {true, false},
		`{"error":{"code":4}}`:                       {false, false},
		`{"error":{"code":100,"is_transient":true}}`: {false, false},
		`{"error":{"code":200}}`:                     {true, false},
	} {
		c := client(t, &fake{fail: func(string, int) (int, string) { return 400, body }})
		_, err := c.Account(context.Background(), "page-token")
		var rejected *platform.Rejected
		if errors.As(err, &rejected) != want.rejected || errors.Is(err, platform.ErrRevoked) != want.revoked {
			t.Error(body, err)
		}
	}
}
