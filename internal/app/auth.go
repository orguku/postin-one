package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"postin.one/internal/secret"
)

const (
	sessionCookie = "session"
	sessionLife   = 30 * 24 * time.Hour
)

type userHandler func(w http.ResponseWriter, r *http.Request, userID int64) error

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (a *App) user(next userHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := a.sessionUser(r)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, http.ErrNoCookie) {
			reply(w, http.StatusUnauthorized, map[string]string{"error": "Sign in first"})
			return
		}
		if err == nil {
			err = next(w, r, userID)
		}
		if err != nil {
			fail(w, err)
		}
	})
}

// sessionUser returns the signed-in user, or pgx.ErrNoRows or http.ErrNoCookie.
func (a *App) sessionUser(r *http.Request) (int64, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return 0, err
	}
	var userID int64
	err = a.db.QueryRow(r.Context(),
		`SELECT user_id FROM sessions WHERE token_hash = $1 AND expires_at > now()`,
		hashToken(cookie.Value)).Scan(&userID)
	return userID, err
}

func (a *App) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: sessionCookie, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true,
		Secure: strings.HasPrefix(a.cfg.BaseURL, "https://"), SameSite: http.SameSiteLaxMode,
	}
}

// startSession signs in only while the password that was checked is still the
// account's password, so a sign-in cannot outlive a reset that overtook it.
func (a *App) startSession(ctx context.Context, w http.ResponseWriter, userID int64, checked []byte) error {
	token := secret.Random()
	tag, err := a.db.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at)
		SELECT $1, id, $3 FROM users WHERE id = $2 AND password_hash = $4 FOR SHARE`,
		hashToken(token), userID, time.Now().Add(sessionLife), checked)
	if err == nil && tag.RowsAffected() != 1 {
		return errWrongLogin
	}
	if err == nil {
		http.SetCookie(w, a.cookie(token, int(sessionLife.Seconds())))
	}
	return err
}

const maxEmail = 254

var errWrongLogin = &problem{http.StatusUnauthorized, "Wrong email or password"}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Adult    bool   `json:"is_adult"`
}

func (a *App) register(w http.ResponseWriter, r *http.Request) error {
	var in credentials
	if err := decode(w, r, &in); err != nil {
		return err
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	switch address, err := mail.ParseAddress(email); {
	case err != nil || address.Address != email || len(email) > maxEmail:
		return bad("Enter a valid email address")
	case !in.Adult:
		return bad("You must be at least 18 years old")
	}
	hash, err := hashPassword(in.Password)
	if err != nil {
		return err
	}
	address, created := a.clientAddress(r), false
	if !a.limit.allow(signupRule, address) {
		return errTooMany
	}
	defer func() {
		if !created {
			a.limit.refund(signupRule, address)
		}
	}()
	var userID int64
	err = a.db.QueryRow(r.Context(), `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`,
		email, hash).Scan(&userID)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return conflict("This email already has an account")
	}
	if err != nil {
		return err
	}
	created = true
	if err := a.startSession(r.Context(), w, userID, hash); err != nil {
		return err
	}
	a.inBackground(userID, email, verifyKind)
	reply(w, http.StatusCreated, map[string]any{"id": userID, "email": email})
	return nil
}

// compared against when the email is unknown, so both answers take as long
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("no such user"), bcrypt.DefaultCost)

func (a *App) login(w http.ResponseWriter, r *http.Request) error {
	var in credentials
	if err := decode(w, r, &in); err != nil {
		return err
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if len(email) > maxEmail {
		return errWrongLogin
	}
	from := email + " " + a.clientAddress(r)
	if a.limit.full(failureRule, from) || a.limit.full(accountFailureRule, email) {
		return errTooMany
	}
	var userID int64
	hash := dummyHash
	err := a.db.QueryRow(r.Context(), `SELECT id, password_hash FROM users WHERE email = $1`, email).Scan(&userID, &hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(in.Password)) != nil || userID == 0 {
		a.limit.allow(failureRule, from)
		a.limit.allow(accountFailureRule, email)
		return errWrongLogin
	}
	if err := a.startSession(r.Context(), w, userID, hash); err != nil {
		return err
	}
	reply(w, http.StatusOK, map[string]any{"id": userID})
	return nil
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if _, err := a.db.Exec(r.Context(), `DELETE FROM sessions WHERE token_hash = $1`, hashToken(cookie.Value)); err != nil {
			fail(w, err)
			return
		}
	}
	http.SetCookie(w, a.cookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) me(w http.ResponseWriter, r *http.Request, userID int64) error {
	var email string
	var used int64
	var verified bool
	err := a.db.QueryRow(r.Context(),
		`SELECT email, (SELECT coalesce(sum(size), 0) FROM media WHERE user_id = users.id)::bigint, verified_at IS NOT NULL
		FROM users WHERE id = $1`, userID).Scan(&email, &used, &verified)
	if err != nil {
		return err
	}
	reply(w, http.StatusOK, map[string]any{"id": userID, "email": email, "verified": verified, "used_bytes": used, "quota_bytes": a.cfg.Quota})
	return nil
}

// deleteAccount erases every row and file of the user.
func (a *App) deleteAccount(w http.ResponseWriter, r *http.Request, userID int64) error {
	var in credentials
	if err := decode(w, r, &in); err != nil {
		return err
	}
	var hash []byte
	if err := a.db.QueryRow(r.Context(), `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash); err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(in.Password)) != nil {
		return &problem{http.StatusForbidden, "Wrong password"}
	}
	channels, err := a.channelIDs(r.Context(), userID)
	if err != nil {
		return err
	}
	for _, id := range channels {
		if err := a.removeChannel(r.Context(), userID, id, nil); err != nil {
			return err
		}
	}
	rows, _ := a.db.Query(r.Context(), `SELECT file FROM media WHERE user_id = $1`, userID)
	files, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM users WHERE id = $1`, userID); err != nil {
		return err
	}
	for _, file := range files {
		a.removeFile(file)
	}
	// an upload that raced the deletion leaves nothing behind either
	os.RemoveAll(filepath.Join(a.cfg.MediaDir, userDir(userID)))
	http.SetCookie(w, a.cookie("", -1))
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// verified is for actions that cost storage or reach a platform: only someone
// who owns the address may take them.
func (a *App) verified(next userHandler) http.Handler {
	return a.user(func(w http.ResponseWriter, r *http.Request, userID int64) error {
		var ok bool
		if err := a.db.QueryRow(r.Context(), `SELECT verified_at IS NOT NULL FROM users WHERE id = $1`, userID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return &problem{http.StatusForbidden, "Confirm your email address first"}
		}
		return next(w, r, userID)
	})
}
