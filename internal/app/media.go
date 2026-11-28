package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"

	"postin.one/internal/mp4"
	"postin.one/internal/platform"
	"postin.one/internal/secret"
)

type media struct {
	ID       int64     `json:"id"`
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	Duration float64   `json:"duration"`
	Created  time.Time `json:"created_at"`
}

func userDir(userID int64) string { return strconv.FormatInt(userID, 10) }

func (a *App) path(file string) string {
	return filepath.Join(a.cfg.MediaDir, filepath.FromSlash(file))
}

func (a *App) removeFile(file string) {
	if err := os.Remove(a.path(file)); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error("could not delete a media file", "file", file, "error", err)
	}
}

func (a *App) source(file string, size int64, duration float64) platform.Media {
	return platform.Media{Size: size, Duration: duration, Open: func() (platform.File, error) {
		return os.Open(a.path(file))
	}}
}

func (a *App) listMedia(w http.ResponseWriter, r *http.Request, userID int64) error {
	rows, _ := a.db.Query(r.Context(),
		`SELECT id, name, size, duration, created_at FROM media WHERE user_id = $1 ORDER BY id DESC`, userID)
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[media])
	if err != nil {
		return err
	}
	reply(w, http.StatusOK, list)
	return nil
}

var (
	errTooLarge = &problem{http.StatusRequestEntityTooLarge, "The video is too large"}
	errFull     = &problem{http.StatusRequestEntityTooLarge, "Your storage is full, delete some videos first"}
)

const (
	// how much a multipart body may exceed the file it carries
	multipartRoom   = 64 << 10
	uploadTimeLimit = 15 * time.Minute
	uploadsAtOnce   = 4
)

type uploadSlots struct {
	mu    sync.Mutex
	users map[int64]bool
}

func (u *uploadSlots) start(userID int64) (func(), bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.users[userID] || len(u.users) >= uploadsAtOnce {
		return nil, false
	}
	u.users[userID] = true
	return func() {
		u.mu.Lock()
		defer u.mu.Unlock()
		delete(u.users, userID)
	}, true
}

func (a *App) uploadMedia(w http.ResponseWriter, r *http.Request, userID int64) error {
	// the quota is only final once the file has arrived, so bound what can be in
	// flight: one upload per user, a few in total, each with a time limit
	done, ok := a.uploads.start(userID)
	if !ok {
		return &problem{http.StatusTooManyRequests, "Another upload is running, try again when it finishes"}
	}
	defer done()
	var disk syscall.Statfs_t
	if err := syscall.Statfs(a.cfg.MediaDir, &disk); err != nil {
		return err
	}
	if int64(disk.Bavail)*int64(disk.Bsize)-max(r.ContentLength, 0) < a.cfg.MinFree {
		slog.Error("upload refused, the media disk is almost full")
		return &problem{http.StatusInsufficientStorage, "Uploads are paused, try again later"}
	}
	if err := http.NewResponseController(w).SetReadDeadline(time.Now().Add(uploadTimeLimit)); err != nil {
		return err
	}
	var already int64
	if err := a.db.QueryRow(r.Context(), `SELECT coalesce(sum(size), 0)::bigint FROM media WHERE user_id = $1`, userID).Scan(&already); err != nil {
		return err
	}
	if already+r.ContentLength-multipartRoom > a.cfg.Quota {
		return errFull
	}
	// room for the multipart framing around the file
	r.Body = http.MaxBytesReader(w, r.Body, a.cfg.MaxVideo+multipartRoom)
	parts, err := r.MultipartReader()
	if err != nil {
		return bad("Send the video as a multipart form")
	}
	part, err := parts.NextPart()
	if err != nil || part.FormName() != "file" {
		return bad(`The form needs a "file" field`)
	}
	dir := filepath.Join(a.cfg.MediaDir, userDir(userID))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, "upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name()) // a no-op once the file is renamed
	defer temp.Close()
	size, err := io.Copy(temp, io.LimitReader(part, a.cfg.MaxVideo+1))
	var limit *http.MaxBytesError
	if size > a.cfg.MaxVideo || errors.As(err, &limit) {
		return errTooLarge
	}
	if err != nil {
		return err
	}
	duration, err := mp4.Seconds(temp, size)
	if err != nil {
		return bad("Upload an MP4 video")
	}

	tx, err := a.db.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	// locking the user row stops parallel uploads from passing the quota together
	var used int64
	if _, err := tx.Exec(r.Context(), `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID); err != nil {
		return err
	}
	if err := tx.QueryRow(r.Context(), `SELECT coalesce(sum(size), 0)::bigint FROM media WHERE user_id = $1`, userID).Scan(&used); err != nil {
		return err
	}
	if used+size > a.cfg.Quota {
		return errFull
	}
	file := userDir(userID) + "/" + secret.Random() + ".mp4"
	if err := os.Rename(temp.Name(), a.path(file)); err != nil {
		return err
	}
	name := filepath.Base(part.FileName())
	var out media
	err = tx.QueryRow(r.Context(), `INSERT INTO media (user_id, file, name, size, duration) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, size, duration, created_at`, userID, file, name, size, duration).
		Scan(&out.ID, &out.Name, &out.Size, &out.Duration, &out.Created)
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		a.removeFile(file)
		return err
	}
	reply(w, http.StatusCreated, out)
	return nil
}

func (a *App) mediaFile(w http.ResponseWriter, r *http.Request, userID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var file string
	if err := a.db.QueryRow(r.Context(), `SELECT file FROM media WHERE id = $1 AND user_id = $2`, id, userID).Scan(&file); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "video/mp4")
	// private videos must not stay in a cache after sign-out or deletion
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, a.path(file))
	return nil
}

func (a *App) deleteMedia(w http.ResponseWriter, r *http.Request, userID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	deleted, err := a.dropMedia(r.Context(), id, userID,
		`SELECT NOT EXISTS (SELECT 1 FROM posts WHERE media_id = $1 AND status IN ('scheduled','publishing'))`)
	if err != nil {
		return err
	}
	if !deleted {
		return conflict("This video does not exist or a waiting post still uses it")
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// dropMedia deletes a video if the check allows it. The row is locked first and
// checked in a second statement: a post being inserted holds a key lock on the
// row, so the check runs after that insert commits and sees it.
func (a *App) dropMedia(ctx context.Context, id, userID int64, check string, args ...any) (bool, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var file string
	err = tx.QueryRow(ctx, `SELECT file FROM media WHERE id = $1 AND user_id = $2 FOR UPDATE`, id, userID).Scan(&file)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var allowed bool
	if err := tx.QueryRow(ctx, check, append([]any{id}, args...)...).Scan(&allowed); err != nil || !allowed {
		return false, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM media WHERE id = $1`, id); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	a.removeFile(file)
	return true, nil
}

// expiredCheck: the video has posts and every one of them is over: delivered
// longer than $2 seconds ago, or failed or canceled longer than $3 seconds ago.
// A waiting post keeps it.
const expiredCheck = `SELECT EXISTS (SELECT 1 FROM posts WHERE media_id = $1)
	AND NOT EXISTS (SELECT 1 FROM posts WHERE media_id = $1 AND (finished_at IS NULL
	  OR status IN ('scheduled','publishing')
	  OR (status IN ('published','inbox') AND finished_at > now() - make_interval(secs => $2))
	  OR (status IN ('failed','canceled') AND finished_at > now() - make_interval(secs => $3))))`

func (a *App) expireMedia(ctx context.Context) error {
	done, failed := a.cfg.KeepDone.Seconds(), a.cfg.KeepFailed.Seconds()
	rows, _ := a.db.Query(ctx, `SELECT DISTINCT m.id, m.user_id FROM media m JOIN posts p ON p.media_id = m.id
		WHERE p.finished_at < now() - make_interval(secs => least($1::float8, $2::float8))`, done, failed)
	candidates, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct{ ID, UserID int64 }])
	if err != nil {
		return err
	}
	for _, c := range candidates {
		if _, err := a.dropMedia(ctx, c.ID, c.UserID, expiredCheck, done, failed); err != nil {
			return err
		}
	}
	return nil
}

// A file younger than this may belong to an upload that is still running.
const orphanAge = 24 * time.Hour

// sweepOrphans removes files without a database row, left by a crash or by a
// deletion that failed after its row was gone.
func (a *App) sweepOrphans(ctx context.Context) error {
	files, err := filepath.Glob(filepath.Join(a.cfg.MediaDir, "*", "*"))
	if err != nil {
		return err
	}
	for _, path := range files {
		info, err := os.Stat(path)
		if err != nil || time.Since(info.ModTime()) < orphanAge {
			continue
		}
		relative, err := filepath.Rel(a.cfg.MediaDir, path)
		if err != nil {
			return err
		}
		var known bool
		if err := a.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM media WHERE file = $1)`,
			filepath.ToSlash(relative)).Scan(&known); err != nil {
			return err
		}
		if !known {
			a.removeFile(filepath.ToSlash(relative))
		}
	}
	return nil
}
