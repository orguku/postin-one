package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"postin.one/internal/platform"
)

type post struct {
	ID        int64           `json:"id"`
	ChannelID *int64          `json:"channel_id"`
	MediaID   *int64          `json:"media_id"`
	Caption   string          `json:"caption"`
	Settings  json.RawMessage `json:"settings"`
	PublishAt time.Time       `json:"publish_at"`
	Status    string          `json:"status"`
	Reason    string          `json:"reason"`
}

const postColumns = `id, channel_id, media_id, caption, settings, publish_at, status, reason`

func (a *App) listPosts(w http.ResponseWriter, r *http.Request, userID int64) error {
	from, to := time.Time{}, time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
	for name, into := range map[string]*time.Time{"from": &from, "to": &to} {
		if value := r.URL.Query().Get(name); value != "" {
			parsed, err := time.Parse(time.RFC3339, value)
			if err != nil {
				return bad("Use RFC 3339 dates")
			}
			*into = parsed
		}
	}
	rows, _ := a.db.Query(r.Context(), `SELECT `+postColumns+` FROM posts
		WHERE user_id = $1 AND publish_at >= $2 AND publish_at < $3 ORDER BY publish_at LIMIT 500`, userID, from, to)
	posts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[post])
	if err != nil {
		return err
	}
	reply(w, http.StatusOK, posts)
	return nil
}

func (a *App) getPost(w http.ResponseWriter, r *http.Request, userID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	rows, _ := a.db.Query(r.Context(), `SELECT `+postColumns+` FROM posts WHERE id = $1 AND user_id = $2`, id, userID)
	found, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[post])
	if err != nil {
		return err
	}
	reply(w, http.StatusOK, found)
	return nil
}

// sameJSON compares two documents regardless of formatting and key order.
func sameJSON(a, b json.RawMessage) bool {
	var x, y any
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && reflect.DeepEqual(x, y)
}

func (a *App) createPost(w http.ResponseWriter, r *http.Request, userID int64) error {
	var in struct {
		RequestID string          `json:"request_id"`
		ChannelID int64           `json:"channel_id"`
		MediaID   int64           `json:"media_id"`
		Caption   string          `json:"caption"`
		Settings  json.RawMessage `json:"settings"`
		PublishAt time.Time       `json:"publish_at"` // empty means now
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if in.RequestID == "" || len(in.RequestID) > 100 {
		return bad("Send a request_id that is unique to this post")
	}
	// A double click or a retried request gets the post it already created. A
	// repeat that asks for something else is refused, never silently dropped.
	existing := func() (post, error) {
		rows, _ := a.db.Query(r.Context(), `SELECT `+postColumns+` FROM posts WHERE user_id = $1 AND request_id = $2`,
			userID, in.RequestID)
		return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[post])
	}
	asked := in.PublishAt
	repeated := func(found post) error {
		same := found.Status != "canceled" && found.ChannelID != nil && *found.ChannelID == in.ChannelID &&
			found.MediaID != nil && *found.MediaID == in.MediaID && found.Caption == in.Caption &&
			sameJSON(found.Settings, in.Settings) &&
			(found.PublishAt.Equal(asked.Truncate(time.Microsecond)) ||
				asked.IsZero() && !found.PublishAt.After(time.Now()))
		if !same {
			return conflict("An earlier version of this post was already saved. Check the calendar before sending it again")
		}
		reply(w, http.StatusOK, found)
		return nil
	}
	if found, err := existing(); !errors.Is(err, pgx.ErrNoRows) {
		if err != nil {
			return err
		}
		return repeated(found)
	}
	publishAt, err := publishTime(in.PublishAt)
	if err != nil {
		return err
	}
	in.PublishAt = publishAt
	var file string
	var size int64
	var duration float64
	err = a.db.QueryRow(r.Context(), `SELECT file, size, duration FROM media WHERE id = $1 AND user_id = $2`,
		in.MediaID, userID).Scan(&file, &size, &duration)
	if errors.Is(err, pgx.ErrNoRows) {
		return bad("Choose one of your videos")
	}
	if err != nil {
		return err
	}
	p, token, err := a.access(r.Context(), userID, in.ChannelID)
	if err != nil {
		return err
	}
	err = p.Validate(r.Context(), token, platform.Post{
		Caption: in.Caption, Settings: in.Settings, Media: a.source(file, size, duration),
	})
	if err != nil {
		return err
	}
	rows, _ := a.db.Query(r.Context(), `INSERT INTO posts
		(user_id, channel_id, media_id, caption, settings, publish_at, next_run_at, request_id)
		VALUES ($1, $2, $3, $4, $5, $6, $6, $7) ON CONFLICT (user_id, request_id) DO NOTHING RETURNING `+postColumns,
		userID, in.ChannelID, in.MediaID, in.Caption, in.Settings, in.PublishAt, in.RequestID)
	created, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[post])
	if errors.Is(err, pgx.ErrNoRows) {
		// the same request won the race a moment ago
		found, err := existing()
		if err != nil {
			return err
		}
		return repeated(found)
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23503" {
		return conflict("The channel or video was just removed")
	}
	if err != nil {
		return err
	}
	reply(w, http.StatusCreated, created)
	return nil
}

// updatePost changes a post that no worker has picked up. The new choices are
// validated like a new post, including the user's agreement.
func (a *App) updatePost(w http.ResponseWriter, r *http.Request, userID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct {
		Caption   string          `json:"caption"`
		Settings  json.RawMessage `json:"settings"`
		PublishAt time.Time       `json:"publish_at"` // empty means now
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if in.PublishAt, err = publishTime(in.PublishAt); err != nil {
		return err
	}
	var channelID, size int64
	var file string
	var duration float64
	err = a.db.QueryRow(r.Context(), `SELECT p.channel_id, m.file, m.size, m.duration FROM posts p
		JOIN media m ON m.id = p.media_id
		WHERE p.id = $1 AND p.user_id = $2 AND p.status = 'scheduled' AND p.channel_id IS NOT NULL`,
		id, userID).Scan(&channelID, &file, &size, &duration)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNotEditable
	}
	if err != nil {
		return err
	}
	p, token, err := a.access(r.Context(), userID, channelID)
	if err != nil {
		return err
	}
	err = p.Validate(r.Context(), token, platform.Post{
		Caption: in.Caption, Settings: in.Settings, Media: a.source(file, size, duration),
	})
	if err != nil {
		return err
	}
	rows, _ := a.db.Query(r.Context(), `UPDATE posts SET caption = $3, settings = $4, publish_at = $5, next_run_at = $5, attempts = 0
		WHERE id = $1 AND user_id = $2 AND status = 'scheduled' RETURNING `+postColumns,
		id, userID, in.Caption, in.Settings, in.PublishAt)
	updated, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[post])
	if errors.Is(err, pgx.ErrNoRows) {
		return errNotEditable
	}
	if err != nil {
		return err
	}
	reply(w, http.StatusOK, updated)
	return nil
}

var errNotEditable = conflict("Only a waiting post can be changed")

func publishTime(at time.Time) (time.Time, error) {
	now := time.Now()
	switch {
	case at.IsZero():
		return now, nil
	case at.Before(now.Add(-5 * time.Minute)):
		return at, bad("Pick a time in the future")
	}
	return at, nil
}

// cancelPost stops a post as long as nothing has been sent. Clearing the lease
// makes a worker that already holds the post fail to save its reference, and it
// never uploads without one.
func (a *App) cancelPost(w http.ResponseWriter, r *http.Request, userID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	tag, err := a.db.Exec(r.Context(), `UPDATE posts SET status = 'canceled', lease = '', finished_at = now()
		WHERE id = $1 AND user_id = $2 AND status IN ('scheduled','publishing') AND ref = ''`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return conflict("This post can no longer be canceled")
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
