package tiktok

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"postin.one/internal/platform"
)

type memory struct{ *bytes.Reader }

func (memory) Close() error { return nil }

func TestUploadRetriesAChunk(t *testing.T) {
	var calls int
	var received []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		body, _ := io.ReadAll(r.Body)
		if calls == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		if r.Header.Get("Content-Range") != "bytes 0-4/5" {
			t.Error(r.Header.Get("Content-Range"))
		}
		received = body
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()
	client := New("key", "secret")
	client.RetryWait = 0
	err := client.Upload(context.Background(), "token", server.URL, platform.Post{Media: platform.Media{Size: 5, Open: func() (platform.File, error) {
		return memory{bytes.NewReader([]byte("video"))}, nil
	}}})
	if err != nil || calls != 2 || string(received) != "video" {
		t.Fatal(err, calls, string(received))
	}
}
