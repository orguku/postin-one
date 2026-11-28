// Package app is the HTTP API and the publishing worker.
package app

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postin.one/internal/mail"
	"postin.one/internal/platform"
	"postin.one/internal/secret"
)

//go:embed schema.sql
var schema string

type Config struct {
	BaseURL    string // public address of the site, no trailing slash
	SourceURL  string // where users get the source code (AGPL-3.0)
	MediaDir   string
	MaxVideo   int64
	Quota      int64
	KeepDone   time.Duration // a video is kept this long after its posts were delivered
	KeepFailed time.Duration // and this long after its last post failed or was canceled
	WebDir     string        // built frontend; empty serves the API only
	MinFree    int64         // uploads stop when the disk has less than this left
	// ClientIPHeader is set only behind a reverse proxy that overwrites it.
	ClientIPHeader string
}

type App struct {
	cfg       Config
	db        *pgxpool.Pool
	box       *secret.Box
	platforms map[string]platform.Platform
	limit     *limiter
	uploads   uploadSlots
	mailer    mail.Sender
	sending   sync.WaitGroup
	senders   chan struct{}
}

func New(ctx context.Context, cfg Config, db *pgxpool.Pool, box *secret.Box, mailer mail.Sender, platforms ...platform.Platform) (*App, error) {
	// ponytail: one idempotent schema file; use numbered migrations before the
	// first change to a table that already holds real data.
	if _, err := db.Exec(ctx, schema); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.MediaDir, 0o700); err != nil {
		return nil, err
	}
	a := &App{cfg: cfg, db: db, box: box, platforms: map[string]platform.Platform{}, limit: newLimiter(), mailer: mailer, senders: make(chan struct{}, sendersAtOnce), uploads: uploadSlots{users: map[int64]bool{}}}
	for _, p := range platforms {
		a.platforms[p.Name()] = p
	}
	return a, nil
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/register", a.open(a.register, authRule))
	mux.HandleFunc("POST /api/login", a.open(a.login, authRule))
	mux.HandleFunc("POST /api/password/forgot", a.open(a.forgot, authRule))
	mux.HandleFunc("POST /api/password/reset", a.open(a.reset, authRule))
	mux.Handle("POST /api/email/verify", a.user(a.verify))
	mux.Handle("POST /api/email/resend", a.user(a.resendVerification))
	mux.HandleFunc("POST /api/logout", a.logout)
	mux.HandleFunc("GET /api/about", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]string{"license": "AGPL-3.0", "source": a.cfg.SourceURL})
	})

	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { fail(w, errNotFound) })
	if a.cfg.WebDir != "" {
		mux.Handle("/", web(a.cfg.WebDir))
	}

	mux.Handle("GET /api/platforms", a.user(a.listPlatforms))
	mux.Handle("GET /api/me", a.user(a.me))
	mux.Handle("DELETE /api/me", a.user(a.deleteAccount))

	mux.Handle("GET /api/channels", a.user(a.listChannels))
	mux.Handle("POST /api/channels/connect/{platform}", a.verified(a.connect))
	mux.Handle("GET /api/oauth/callback/{platform}", a.user(a.callback))
	mux.Handle("GET /api/channels/{id}/options", a.user(a.options))
	mux.Handle("DELETE /api/channels/{id}", a.user(a.disconnect))

	mux.Handle("GET /api/media", a.user(a.listMedia))
	mux.Handle("POST /api/media", a.verified(a.uploadMedia))
	mux.Handle("GET /api/media/{id}/file", a.user(a.mediaFile))
	mux.Handle("DELETE /api/media/{id}", a.user(a.deleteMedia))

	mux.Handle("GET /api/posts", a.user(a.listPosts))
	mux.Handle("POST /api/posts", a.verified(a.createPost))
	mux.Handle("GET /api/posts/{id}", a.user(a.getPost))
	mux.Handle("PUT /api/posts/{id}", a.user(a.updatePost))
	mux.Handle("DELETE /api/posts/{id}", a.user(a.cancelPost))

	return secureHeaders(http.NewCrossOriginProtection().Handler(mux))
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		// avatars come from the platforms' own hosts, hence img-src https:
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' https: data:; media-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// web serves the built frontend; any path that is not a file gets the app, which
// routes it in the browser.
func web(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(path.Clean("/"+r.URL.Path))))
		// build files carry a hash in their name; the page that names them does not
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			if err != nil || info.IsDir() {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		if err != nil || info.IsDir() {
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
}

func (a *App) listPlatforms(w http.ResponseWriter, _ *http.Request, _ int64) error {
	reply(w, http.StatusOK, slices.Sorted(maps.Keys(a.platforms)))
	return nil
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

// problem is an error whose message is meant for the user.
type problem struct {
	status  int
	message string
}

func (p *problem) Error() string { return p.message }

func bad(message string) error      { return &problem{http.StatusBadRequest, message} }
func conflict(message string) error { return &problem{http.StatusConflict, message} }

var errNotFound = &problem{http.StatusNotFound, "Not found"}

func fail(w http.ResponseWriter, err error) {
	var p *problem
	var rejected *platform.Rejected
	switch {
	case errors.As(err, &p):
		reply(w, p.status, map[string]string{"error": p.message})
	case errors.As(err, &rejected):
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": rejected.Reason})
	case errors.Is(err, pgx.ErrNoRows):
		reply(w, http.StatusNotFound, map[string]string{"error": errNotFound.message})
	default:
		slog.Error("request failed", "error", safe(err))
		reply(w, http.StatusInternalServerError, map[string]string{"error": "Something went wrong, try again"})
	}
}

func decode(w http.ResponseWriter, r *http.Request, into any) error {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(into); err != nil {
		return bad("The request body is not valid")
	}
	return nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, errNotFound
	}
	return id, nil
}
