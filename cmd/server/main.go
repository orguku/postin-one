// Command server runs the PostIn.one API and publishing worker.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"postin.one/internal/app"
	"postin.one/internal/mail"
	"postin.one/internal/platform"
	"postin.one/internal/platform/facebook"
	"postin.one/internal/platform/tiktok"
	"postin.one/internal/platform/youtube"
	"postin.one/internal/secret"
)

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func number(name string, fallback int64) (int64, error) {
	value, err := strconv.ParseInt(env(name, strconv.FormatInt(fallback, 10)), 10, 64)
	if err != nil || value <= 0 {
		return 0, errors.New(name + " must be a positive number")
	}
	return value, nil
}

// Publishing workers running side by side; one slow upload must not hold back
// every other post.
const defaultWorkers = 4

// A public site must really send mail; local development prints it.
func sender() (mail.Sender, error) {
	if address := os.Getenv("SMTP_URL"); address != "" {
		return mail.NewSMTP(address, os.Getenv("MAIL_FROM"))
	}
	if strings.HasPrefix(os.Getenv("BASE_URL"), "https://") {
		return nil, errors.New("SMTP_URL and MAIL_FROM are required on a public site")
	}
	return mail.Console{}, nil
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	maxVideo, err1 := number("MAX_VIDEO_MB", 250)
	quota, err2 := number("QUOTA_MB", 2048)
	keepDone, err3 := number("KEEP_DONE_HOURS", 48)
	keepFailed, err8 := number("KEEP_FAILED_HOURS", 72)
	workers, err4 := number("WORKERS", defaultWorkers)
	box, err5 := secret.New(os.Getenv("ENCRYPTION_KEY"))
	minFree, err6 := number("MIN_FREE_MB", 2048)
	mailer, err7 := sender()
	if err := errors.Join(err1, err2, err3, err4, err5, err6, err7, err8); err != nil {
		return err
	}
	if strings.HasPrefix(env("BASE_URL", ""), "https://") && os.Getenv("SOURCE_URL") == "" {
		return errors.New("SOURCE_URL is required on a public site: AGPL-3.0 users must be able to get the source")
	}
	pool, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	// a token refresh holds a connection while the platform answers
	pool.MaxConns = max(pool.MaxConns, int32(workers)*3+8)
	db, err := pgxpool.NewWithConfig(ctx, pool)
	if err != nil {
		return err
	}
	defer db.Close()

	if strings.HasPrefix(os.Getenv("BASE_URL"), "https://") && os.Getenv("CLIENT_IP_HEADER") == "" {
		slog.Warn("CLIENT_IP_HEADER is empty: behind a reverse proxy every visitor shares one rate limit")
	}
	var platforms []platform.Platform
	// a platform is on when both of its credentials are set
	for _, p := range []struct {
		id, secret string
		new        func(id, secret string) platform.Platform
	}{
		{"TIKTOK_CLIENT_KEY", "TIKTOK_CLIENT_SECRET", func(i, s string) platform.Platform { return tiktok.New(i, s) }},
		{"FACEBOOK_APP_ID", "FACEBOOK_APP_SECRET", func(i, s string) platform.Platform { return facebook.New(i, s) }},
		{"YOUTUBE_CLIENT_ID", "YOUTUBE_CLIENT_SECRET", func(i, s string) platform.Platform { return youtube.New(i, s) }},
	} {
		if id, secret := os.Getenv(p.id), os.Getenv(p.secret); id != "" && secret != "" {
			platforms = append(platforms, p.new(id, secret))
		} else {
			slog.Warn("a platform is off", "set", p.id+" and "+p.secret)
		}
	}

	service, err := app.New(ctx, app.Config{
		BaseURL:    strings.TrimRight(env("BASE_URL", "http://localhost:8090"), "/"),
		SourceURL:  os.Getenv("SOURCE_URL"),
		MediaDir:   env("MEDIA_DIR", "data/media"),
		MaxVideo:   maxVideo << 20,
		Quota:      quota << 20,
		KeepDone:   time.Duration(keepDone) * time.Hour,
		KeepFailed: time.Duration(keepFailed) * time.Hour,
		WebDir:     env("WEB_DIR", "web/dist"),
		MinFree:    minFree << 20,

		ClientIPHeader: os.Getenv("CLIENT_IP_HEADER"),
	}, db, box, mailer, platforms...)
	if err != nil {
		return err
	}

	var running sync.WaitGroup
	running.Go(func() { service.Clean(ctx) })
	running.Go(func() { service.Notify(ctx) })
	for range workers {
		running.Go(func() { service.Work(ctx) })
	}

	server := &http.Server{
		Addr: env("ADDR", "127.0.0.1:8090"), Handler: service.Handler(),
		ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute,
	}
	// ListenAndServe returns as soon as shutdown begins, so wait for it to end
	running.Go(func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		server.Shutdown(shutdown)
	})
	slog.Info("listening", "address", server.Addr)
	err = server.ListenAndServe()
	stop()
	running.Wait()
	service.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func main() {
	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}
