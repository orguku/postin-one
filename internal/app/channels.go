package app

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"

	"postin.one/internal/platform"
	"postin.one/internal/secret"
)

type channel struct {
	ID       int64  `json:"id"`
	Platform string `json:"platform"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar"`
	// The platform's own identifier, for links back to the channel.
	Account string `json:"account_id"`
}

func (a *App) listChannels(w http.ResponseWriter, r *http.Request, userID int64) error {
	rows, _ := a.db.Query(r.Context(),
		`SELECT id, platform, name, avatar, account_id FROM channels WHERE user_id = $1 ORDER BY id`, userID)
	channels, err := pgx.CollectRows(rows, pgx.RowToStructByPos[channel])
	if err != nil {
		return err
	}
	reply(w, http.StatusOK, channels)
	return nil
}

func (a *App) redirectURI(name string) string {
	return a.cfg.BaseURL + "/api/oauth/callback/" + name
}

func (a *App) platform(name string) (platform.Platform, error) {
	if p, ok := a.platforms[name]; ok {
		return p, nil
	}
	return nil, errNotFound
}

// shareLife is how long a connection link made to be sent to someone else
// stays usable. The link works once.
const shareLife = 24 * time.Hour

// connect starts a connection in this browser, or with ?share=1 makes a link
// that whoever opens it can finish with their own account, signed in or not.
func (a *App) connect(w http.ResponseWriter, r *http.Request, userID int64) error {
	p, err := a.platform(r.PathValue("platform"))
	if err != nil {
		return err
	}
	shared := r.URL.Query().Get("share") == "1"
	life := 10 * time.Minute
	if shared {
		life = shareLife
	}
	state := secret.Random()
	_, err = a.db.Exec(r.Context(),
		`INSERT INTO oauth_states (state, user_id, platform, expires_at, shared) VALUES ($1, $2, $3, now() + make_interval(secs => $4), $5)`,
		state, userID, p.Name(), life.Seconds(), shared)
	if err != nil {
		return err
	}
	out := map[string]string{"url": p.AuthURL(state, a.redirectURI(p.Name()))}
	if shared {
		// the code follows "#", so it never reaches server logs
		out["link"] = a.cfg.BaseURL + "/connect#" + state
	}
	reply(w, http.StatusOK, out)
	return nil
}

// sharedLink tells the person who opened a connection link whose account the
// channel would join, before they allow anything on the platform.
func (a *App) sharedLink(w http.ResponseWriter, r *http.Request) error {
	var name, email string
	err := a.db.QueryRow(r.Context(), `SELECT s.platform, u.email FROM oauth_states s JOIN users u ON u.id = s.user_id
		WHERE s.state = $1 AND s.shared AND s.expires_at > now()`, r.PathValue("state")).Scan(&name, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return &problem{http.StatusNotFound, "This connection link expired or was already used. Ask for a new one"}
	}
	if err != nil {
		return err
	}
	p, err := a.platform(name)
	if err != nil {
		return err
	}
	reply(w, http.StatusOK, map[string]string{"platform": name, "owner": email, "url": p.AuthURL(r.PathValue("state"), a.redirectURI(name))})
	return nil
}

// tokenContext ties a stored token to its owner and platform account.
func tokenContext(userID int64, name, account, kind string) string {
	raw := url.Values{"a": {account}, "k": {kind}, "p": {name}}
	raw.Set("u", userDir(userID))
	return raw.Encode()
}

// callback is opened by the browser coming back from the platform, so every
// outcome is a page of the app, never a JSON error. The browser of a shared
// link may belong to someone else, who gets a page that needs no session.
func (a *App) callback(w http.ResponseWriter, r *http.Request) {
	viewer, err := a.sessionUser(r)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) && !errors.Is(err, http.ErrNoCookie) {
		slog.Warn("could not read the session", "error", safe(err))
	}
	outcome, owner, err := a.finishConnection(r, viewer)
	if err != nil {
		slog.Warn("could not connect a channel", "platform", r.PathValue("platform"), "error", safe(err))
		outcome = "error"
	}
	page := "/connect"
	if viewer != 0 && (owner == viewer || owner == 0) {
		page = "/app/channels"
	}
	http.Redirect(w, r, a.cfg.BaseURL+page+"?connect="+outcome, http.StatusSeeOther)
}

// finishConnection returns the user the channels were added to. viewer is the
// signed-in user, or 0.
func (a *App) finishConnection(r *http.Request, viewer int64) (string, int64, error) {
	p, err := a.platform(r.PathValue("platform"))
	if err != nil {
		return "", 0, err
	}
	// single use, and unless shared, only for the user who started the connection
	var userID int64
	err = a.db.QueryRow(r.Context(),
		`DELETE FROM oauth_states WHERE state = $1 AND platform = $2 AND expires_at > now() AND (shared OR user_id = $3) RETURNING user_id`,
		r.URL.Query().Get("state"), p.Name(), viewer).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, bad("This connection link expired, start again")
	}
	if err != nil {
		return "", 0, err
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		if r.URL.Query().Get("error") == "access_denied" {
			return "canceled", userID, nil
		}
		return "", userID, errors.New("the platform returned no code: " + r.URL.Query().Get("error"))
	}
	grants, err := p.Exchange(r.Context(), code, a.redirectURI(p.Name()))
	if err != nil {
		return "", userID, err
	}
	tx, err := a.db.Begin(r.Context())
	if err != nil {
		return "", userID, err
	}
	defer tx.Rollback(r.Context())
	for _, grant := range grants {
		token, account := grant.Token, grant.Account
		_, err = tx.Exec(r.Context(), `
			INSERT INTO channels (user_id, platform, account_id, name, avatar, access_token, refresh_token, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (user_id, platform, account_id) DO UPDATE SET
			  name = excluded.name, avatar = excluded.avatar, access_token = excluded.access_token,
			  refresh_token = excluded.refresh_token, expires_at = excluded.expires_at, checked_at = now(), confirmed_at = now()`,
			userID, p.Name(), account.ID, account.Name, account.Avatar,
			a.box.Seal(token.Access, tokenContext(userID, p.Name(), account.ID, "access")),
			a.box.Seal(token.Refresh, tokenContext(userID, p.Name(), account.ID, "refresh")),
			token.ExpiresAt)
		if err != nil {
			return "", userID, err
		}
	}
	return "ok", userID, tx.Commit(r.Context())
}

const (
	// how long a channel may go without the platform confirming its access
	recheckEvery = 7 * 24 * time.Hour
	// stored account data is not kept longer than this without a confirmation,
	// inside the 30 days YouTube's policy allows
	unconfirmedLimit = 29 * 24 * time.Hour
)

type dueChannel struct {
	ID, UserID        int64
	Platform, Account string
	Refresh           []byte
	Stale             bool
}

// checkChannels reads connected accounts again. A channel is deleted where the
// platform proves the user's access is gone, or after a month without any
// confirmation. Any other failure is only tried again later.
func (a *App) checkChannels(ctx context.Context) error {
	rows, _ := a.db.Query(ctx, `SELECT id, user_id, platform, account_id, refresh_token,
		  confirmed_at < now() - make_interval(secs => $2)
		FROM channels WHERE checked_at < now() - make_interval(secs => $1) ORDER BY checked_at LIMIT 500`,
		recheckEvery.Seconds(), unconfirmedLimit.Seconds())
	due, err := pgx.CollectRows(rows, pgx.RowToStructByPos[dueChannel])
	if err != nil {
		return err
	}
	for _, c := range due {
		// a platform that is switched off here proves nothing either way
		if _, configured := a.platforms[c.Platform]; !configured {
			continue
		}
		p, token, err := a.access(ctx, c.UserID, c.ID)
		var account platform.Account
		if err == nil {
			account, err = p.Account(ctx, token)
		}
		if err == nil && account.ID != "" && account.ID != c.Account {
			err = errors.New("the platform answered for another account")
		}
		switch {
		case errors.Is(err, platform.ErrRevoked) || err != nil && c.Stale && ctx.Err() == nil:
			slog.Info("access has ended, deleting the channel", "channel", c.ID)
			// only the connection that was checked: the user may have just reconnected
			err = a.removeChannel(ctx, c.UserID, c.ID, c.Refresh)
		case err == nil:
			_, err = a.db.Exec(ctx, `UPDATE channels SET name = $2, avatar = $3, checked_at = now(), confirmed_at = now() WHERE id = $1`,
				c.ID, account.Name, account.Avatar)
		default:
			// try again tomorrow, so that failing channels do not hold back the rest
			slog.Warn("could not check a channel", "channel", c.ID, "error", safe(err))
			_, err = a.db.Exec(ctx, `UPDATE channels SET checked_at = now() - make_interval(secs => $2) WHERE id = $1`,
				c.ID, (recheckEvery - 24*time.Hour).Seconds())
		}
		if err != nil && !errors.Is(err, errNotFound) {
			return err
		}
	}
	return nil
}

// access returns the platform and a usable access token of a user's channel,
// refreshing it first when it is about to expire.
func (a *App) access(ctx context.Context, userID, channelID int64) (platform.Platform, string, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return nil, "", err
	}
	defer tx.Rollback(ctx)
	var name, account string
	var sealedAccess, sealedRefresh []byte
	var expires time.Time
	// the row lock stops two refreshes from overwriting a rotated refresh token
	err = tx.QueryRow(ctx, `SELECT platform, account_id, access_token, refresh_token, expires_at
		FROM channels WHERE id = $1 AND user_id = $2 FOR NO KEY UPDATE`, channelID, userID).
		Scan(&name, &account, &sealedAccess, &sealedRefresh, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", errNotFound
	}
	if err != nil {
		return nil, "", err
	}
	p, ok := a.platforms[name]
	if !ok {
		return nil, "", bad("This platform is not configured")
	}
	access, err := a.box.Open(sealedAccess, tokenContext(userID, name, account, "access"))
	if err != nil {
		return nil, "", err
	}
	if time.Until(expires) > 10*time.Minute {
		return p, access, nil
	}
	refresh, err := a.box.Open(sealedRefresh, tokenContext(userID, name, account, "refresh"))
	if err != nil {
		return nil, "", err
	}
	// the platform may replace the refresh token, so once asked, finish saving
	// the answer even if the caller gives up
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), platformTimeout)
	defer cancel()
	token, err := p.Refresh(ctx, refresh)
	if err != nil {
		return nil, "", err
	}
	if token.Refresh == "" {
		token.Refresh = refresh
	}
	_, err = tx.Exec(ctx, `UPDATE channels SET access_token = $1, refresh_token = $2, expires_at = $3 WHERE id = $4`,
		a.box.Seal(token.Access, tokenContext(userID, name, account, "access")),
		a.box.Seal(token.Refresh, tokenContext(userID, name, account, "refresh")),
		token.ExpiresAt, channelID)
	if err != nil {
		return nil, "", err
	}
	return p, token.Access, tx.Commit(ctx)
}

func (a *App) options(w http.ResponseWriter, r *http.Request, userID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	p, token, err := a.access(r.Context(), userID, id)
	if err != nil {
		return err
	}
	options, err := p.Options(r.Context(), token)
	if err != nil {
		return err
	}
	reply(w, http.StatusOK, options)
	return nil
}

func (a *App) channelIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, _ := a.db.Query(ctx, `SELECT id FROM channels WHERE user_id = $1`, userID)
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

const platformTimeout = 30 * time.Second

// removeChannel erases the tokens and cancels what was waiting, then revokes
// access on the platform as a best effort. The local deletion comes first and
// does not depend on the platform answering or the caller waiting.
//
// ended is nil when the user asked. Otherwise the app found that access ended:
// it is the refresh token that was checked, nothing happens if the row has
// changed since, and waiting posts fail so that the owner is told.
func (a *App) removeChannel(ctx context.Context, userID, id int64, ended []byte) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*platformTimeout)
	defer cancel()
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var name, account string
	var sealedAccess, sealedRefresh []byte
	var expires time.Time
	err = tx.QueryRow(ctx, `SELECT platform, account_id, access_token, refresh_token, expires_at
		FROM channels WHERE id = $1 AND user_id = $2 FOR UPDATE`, id, userID).
		Scan(&name, &account, &sealedAccess, &sealedRefresh, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNotFound
	}
	if err != nil {
		return err
	}
	if ended != nil && !bytes.Equal(ended, sealedRefresh) {
		return nil
	}
	_, err = tx.Exec(ctx, `UPDATE posts SET
		  status = CASE WHEN ref = '' AND NOT $3 THEN 'canceled' ELSE 'failed' END,
		  reason = CASE
		    WHEN ref <> '' THEN 'The channel was removed while posting. Check the account on the platform'
		    WHEN $3 THEN 'Access to this channel ended, so the post was not sent. Connect the channel again'
		    ELSE 'The channel was disconnected' END,
		  lease = '', finished_at = now()
		WHERE channel_id = $1 AND user_id = $2 AND status IN ('scheduled','publishing')`, id, userID, ended != nil)
	if err != nil {
		return err
	}
	// publication references come from the platform, so they go with the channel
	if _, err := tx.Exec(ctx, `UPDATE posts SET ref = '' WHERE channel_id = $1`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM channels WHERE id = $1`, id); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	// revoking can end the grant for everyone connected to the same account, so
	// it waits until nobody else here uses it
	var shared bool
	if err := a.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM channels WHERE platform = $1 AND account_id = $2)`,
		name, account).Scan(&shared); err != nil || shared {
		return err
	}
	if err := a.revoke(ctx, userID, name, account, sealedAccess, sealedRefresh, expires); err != nil {
		slog.Warn("tokens are deleted, but revoking access failed", "channel", id, "error", safe(err))
	}
	return nil
}

func (a *App) revoke(ctx context.Context, userID int64, name, account string, sealedAccess, sealedRefresh []byte, expires time.Time) error {
	p, ok := a.platforms[name]
	if !ok {
		return errors.New("the platform is not configured")
	}
	access, err := a.box.Open(sealedAccess, tokenContext(userID, name, account, "access"))
	if err != nil {
		return err
	}
	if time.Until(expires) < time.Minute {
		refresh, err := a.box.Open(sealedRefresh, tokenContext(userID, name, account, "refresh"))
		if err != nil {
			return err
		}
		token, err := p.Refresh(ctx, refresh)
		if err != nil {
			return err
		}
		access = token.Access
	}
	return p.Revoke(ctx, access)
}

func (a *App) disconnect(w http.ResponseWriter, r *http.Request, userID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := a.removeChannel(r.Context(), userID, id, nil); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
