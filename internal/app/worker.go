package app

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"

	"postin.one/internal/platform"
	"postin.one/internal/secret"
)

const (
	leaseLife     = 2 * time.Minute
	pollEvery     = 15 * time.Second
	giveUpAfter   = time.Hour
	startAttempts = 5
	minPolls      = 3
	uncertain     = "We could not confirm the result. Check the account on the platform before posting again"
)

// mail servers repeat the recipient in their refusals
var emailPattern = regexp.MustCompile(`[^\s<>"',:;]+@[^\s<>"',:;]+`)

// safe prepares an error for the log: it drops the request address from network
// errors, since upload links are secrets, and hides email addresses.
func safe(err error) string {
	text := err.Error()
	var network *url.Error
	if errors.As(err, &network) {
		text = network.Op + ": " + network.Err.Error()
	}
	return emailPattern.ReplaceAllString(text, "[email]")
}

type job struct {
	id, userID int64
	channelID  *int64
	caption    string
	settings   json.RawMessage
	ref        string
	attempts   int
	started    time.Time
	lease      string
	file       *string
	size       *int64
	duration   *float64
}

// claim takes the next due post. A post whose worker died is claimable again
// once its lease runs out.
func (a *App) claim(ctx context.Context) (*job, error) {
	j := job{lease: secret.Random()}
	err := a.db.QueryRow(ctx, `
		WITH due AS (
		  SELECT id FROM posts
		  WHERE status IN ('scheduled','publishing') AND next_run_at <= now()
		    AND (locked_until IS NULL OR locked_until < now())
		  ORDER BY next_run_at FOR UPDATE SKIP LOCKED LIMIT 1
		), taken AS (
		  UPDATE posts p SET status = 'publishing', lease = $1, locked_until = now() + make_interval(secs => $2),
		    started_at = coalesce(started_at, now())
		  FROM due WHERE p.id = due.id RETURNING p.*
		)
		SELECT t.id, t.user_id, t.channel_id, t.caption, t.settings, t.ref, t.attempts, t.started_at,
		  m.file, m.size, m.duration
		FROM taken t LEFT JOIN media m ON m.id = t.media_id`, j.lease, leaseLife.Seconds()).
		Scan(&j.id, &j.userID, &j.channelID, &j.caption, &j.settings, &j.ref, &j.attempts, &j.started,
			&j.file, &j.size, &j.duration)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &j, err
}

var errLeaseLost = errors.New("another worker owns this post")

// write changes a post only while this worker still holds its lease.
func (a *App) write(ctx context.Context, j *job, set string, args ...any) error {
	tag, err := a.db.Exec(ctx, `UPDATE posts SET `+set+` WHERE id = $1 AND lease = $2 AND status = 'publishing'`,
		append([]any{j.id, j.lease}, args...)...)
	if err == nil && tag.RowsAffected() != 1 {
		err = errLeaseLost
	}
	return err
}

func (a *App) finish(ctx context.Context, j *job, status, reason string) error {
	return a.write(ctx, j, `status = $3, reason = $4, ref = '', lease = '', locked_until = NULL, finished_at = now()`, status, reason)
}

func (a *App) later(ctx context.Context, j *job, wait time.Duration, attempts int) error {
	return a.write(ctx, j, `next_run_at = now() + make_interval(secs => $3), attempts = $4, lease = '', locked_until = NULL`,
		wait.Seconds(), attempts)
}

// beforeStart handles an error raised while nothing has been sent, when trying
// again cannot create a duplicate.
func (a *App) beforeStart(ctx context.Context, j *job, err error) error {
	var rejected *platform.Rejected
	var p *problem
	switch {
	case errors.As(err, &rejected):
		return a.finish(ctx, j, "failed", rejected.Reason)
	case errors.As(err, &p):
		return a.finish(ctx, j, "failed", p.message)
	case j.attempts+1 >= startAttempts:
		return a.finish(ctx, j, "failed", "The platform did not respond after several attempts")
	}
	slog.Warn("will retry a post", "post", j.id, "error", safe(err))
	return a.later(ctx, j, time.Minute<<j.attempts, j.attempts+1)
}

// publish moves one claimed post forward. Once a publication reference is
// stored, it only ever asks for the status: it never starts again.
func (a *App) publish(ctx context.Context, j *job) error {
	if j.channelID == nil {
		return a.finish(ctx, j, "failed", "The channel was disconnected")
	}
	p, token, err := a.access(ctx, j.userID, *j.channelID)
	if j.ref != "" {
		var status platform.Status
		if err == nil {
			status, err = p.Status(ctx, token, j.ref)
		}
		switch {
		case err == nil && status.State == platform.Published:
			return a.finish(ctx, j, "published", "")
		case err == nil && status.State == platform.Delivered:
			return a.finish(ctx, j, "inbox", "")
		case err == nil && status.State == platform.Failed:
			return a.finish(ctx, j, "failed", status.Reason)
		case time.Since(j.started) > giveUpAfter && j.attempts >= minPolls:
			return a.finish(ctx, j, "failed", uncertain)
		}
		if err != nil {
			slog.Warn("could not read a post status", "post", j.id, "error", safe(err))
		}
		return a.later(ctx, j, pollEvery, j.attempts+1)
	}

	if err != nil {
		return a.beforeStart(ctx, j, err)
	}
	if j.file == nil {
		return a.finish(ctx, j, "failed", "The video was deleted")
	}
	// backups hold no videos, so after a restore the row can outlive its file
	if _, err := os.Stat(a.path(*j.file)); errors.Is(err, fs.ErrNotExist) {
		return a.finish(ctx, j, "failed", "The video file is missing. Upload the video again")
	}
	out := platform.Post{Caption: j.caption, Settings: j.settings, Media: a.source(*j.file, *j.size, *j.duration)}
	// the account settings may have changed since the post was scheduled
	if err := p.Validate(ctx, token, out); err != nil {
		return a.beforeStart(ctx, j, err)
	}
	ref, uploadURL, err := p.Start(ctx, token, out)
	if err != nil {
		return a.beforeStart(ctx, j, err)
	}
	// stored before any content leaves, so a crash from here on never resends
	if err := a.write(ctx, j, `ref = $3, attempts = 0, started_at = now()`, ref); err != nil {
		return err
	}
	if err := p.Upload(ctx, token, uploadURL, out); err != nil {
		slog.Warn("upload interrupted, waiting for the platform's status", "post", j.id, "error", safe(err))
	}
	// the time allowed for a result, and the poll count, start after the upload
	if err := a.write(ctx, j, `started_at = now()`); err != nil {
		return err
	}
	return a.later(ctx, j, pollEvery, 0)
}

// RunOnce processes one due post and reports whether there was one.
func (a *App) RunOnce(ctx context.Context) (bool, error) {
	j, err := a.claim(ctx)
	if err != nil || j == nil {
		return false, err
	}
	// keep the lease alive during long uploads, and stop if it is lost
	work, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		tick := time.NewTicker(leaseLife / 4)
		defer tick.Stop()
		for {
			select {
			case <-work.Done():
				return
			case <-tick.C:
				err := a.write(work, j, `locked_until = now() + make_interval(secs => $3)`, leaseLife.Seconds())
				if errors.Is(err, errLeaseLost) {
					cancel()
				}
			}
		}
	}()
	return true, a.publish(work, j)
}

// Work runs the queue until the context ends.
func (a *App) Work(ctx context.Context) {
	idle := time.NewTicker(5 * time.Second)
	defer idle.Stop()
	for {
		busy, err := a.RunOnce(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Error("worker", "error", safe(err))
		}
		if busy && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-idle.C:
		}
	}
}

// Clean deletes expired data at start and then every hour. It runs apart from
// the queue, so a busy queue cannot postpone it.
func (a *App) Clean(ctx context.Context) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		_, sessions := a.db.Exec(ctx, `DELETE FROM sessions WHERE expires_at < now()`)
		_, states := a.db.Exec(ctx, `DELETE FROM oauth_states WHERE expires_at < now()`)
		_, codes := a.db.Exec(ctx, `DELETE FROM email_tokens WHERE expires_at < now()`)
		// an unconfirmed account can hold no channel or video, so rows are all it has
		_, unverified := a.db.Exec(ctx, `DELETE FROM users u WHERE verified_at IS NULL AND created_at < now() - make_interval(secs => $1)
			AND NOT EXISTS (SELECT 1 FROM channels WHERE user_id = u.id)
			AND NOT EXISTS (SELECT 1 FROM media WHERE user_id = u.id)
			AND NOT EXISTS (SELECT 1 FROM posts WHERE user_id = u.id)`,
			unverifiedLife.Seconds())
		a.limit.purge()
		if err := errors.Join(a.checkChannels(ctx), a.expireMedia(ctx), a.sweepOrphans(ctx), sessions, states, codes, unverified); err != nil && ctx.Err() == nil {
			slog.Error("cleanup", "error", safe(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
