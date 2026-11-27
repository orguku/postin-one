package app

// Email verification, password reset and failure notices.

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"postin.one/internal/mail"
	"postin.one/internal/secret"
)

const (
	verifyKind = "verify"
	resetKind  = "reset"
	verifyLife = 24 * time.Hour
	resetLife  = time.Hour
	// the same message is not sent to an address more often than this
	mailPause = time.Minute
	// accounts that never confirm their address are removed after this long
	unverifiedLife = 48 * time.Hour
)

// sendLink stores a one-time code and mails the link that carries it. The code
// goes after "#", which browsers do not send to servers or in referrers.
func (a *App) sendLink(ctx context.Context, userID int64, email, kind string) error {
	token := secret.Random()
	life := verifyLife
	if kind == resetKind {
		life = resetLife
	}
	stored, err := a.storeToken(ctx, userID, kind, token, life)
	if err != nil || !stored {
		return err
	}
	if !a.limit.allow(mailRule, kind+" "+email) {
		return nil
	}
	link := a.cfg.BaseURL + "/" + kind + "#token=" + token
	message := mail.Message{To: email, Subject: "Xác minh email / Confirm your email - PostIn.one",
		Text: "Mở link sau để xác minh email, rồi đăng nhập nếu được hỏi.\nOpen this link to confirm your email, signing in if asked.\n\n" + link +
			"\n\nNếu bạn không tạo tài khoản, hãy bỏ qua email này.\nIf you did not create an account, ignore this email."}
	if kind == resetKind {
		message.Subject = "Đặt lại mật khẩu / Reset your password - PostIn.one"
		message.Text = "Mở link sau để đặt mật khẩu mới (hết hạn sau 1 giờ).\nOpen this link to set a new password (expires in 1 hour).\n\n" + link +
			"\n\nNếu bạn không yêu cầu, hãy bỏ qua email này.\nIf you did not ask for this, ignore this email."
	}
	if err := a.mailer.Send(ctx, message); err != nil {
		// nothing arrived, so the next request must not wait for the pause
		_, cleanup := a.db.Exec(context.WithoutCancel(ctx), `DELETE FROM email_tokens WHERE token_hash = $1`, hashToken(token))
		return errors.Join(err, cleanup)
	}
	return nil
}

// storeToken saves a code unless one was just issued. The lock on the user row
// makes parallel requests take turns, so the pause cannot be raced.
func (a *App) storeToken(ctx context.Context, userID int64, kind, token string, life time.Duration) (bool, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID); err != nil {
		return false, err
	}
	tag, err := tx.Exec(ctx, `INSERT INTO email_tokens (token_hash, user_id, kind, expires_at)
		SELECT $1, $2, $3, $4 WHERE NOT EXISTS
		  (SELECT 1 FROM email_tokens WHERE user_id = $2 AND kind = $3 AND created_at > clock_timestamp() - make_interval(secs => $5))`,
		hashToken(token), userID, kind, time.Now().Add(life), mailPause.Seconds())
	if err != nil || tag.RowsAffected() == 0 {
		return false, err
	}
	return true, tx.Commit(ctx)
}

// Messages being sent at the same time.
const sendersAtOnce = 4

// inBackground sends without making the caller wait, so the response time does
// not tell whether an address has an account. Shutdown waits for it.
func (a *App) inBackground(userID int64, email, kind string) {
	a.sending.Go(func() {
		a.senders <- struct{}{}
		defer func() { <-a.senders }()
		ctx, cancel := context.WithTimeout(context.Background(), platformTimeout)
		defer cancel()
		if err := a.sendLink(ctx, userID, email, kind); err != nil {
			slog.Error("could not send a message", "kind", kind, "user", userID, "error", safe(err))
		}
	})
}

// Wait blocks until messages already being sent are done.
func (a *App) Wait() { a.sending.Wait() }

// useToken consumes a one-time code and returns its owner.
func useToken(ctx context.Context, tx pgx.Tx, token, kind string) (int64, error) {
	var userID int64
	err := tx.QueryRow(ctx, `DELETE FROM email_tokens WHERE token_hash = $1 AND kind = $2 AND expires_at > now()
		RETURNING user_id`, hashToken(token), kind).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, bad("This link has expired or was already used")
	}
	return userID, err
}

func (a *App) resendVerification(w http.ResponseWriter, r *http.Request, userID int64) error {
	var email string
	var verified bool
	if err := a.db.QueryRow(r.Context(), `SELECT email, verified_at IS NOT NULL FROM users WHERE id = $1`, userID).
		Scan(&email, &verified); err != nil {
		return err
	}
	if !verified {
		a.inBackground(userID, email, verifyKind)
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

// verify needs a session of the same account. A link alone proves only that
// someone reads the mailbox, not that they chose this account's password:
// otherwise whoever registered another person's address would get it confirmed.
func (a *App) verify(w http.ResponseWriter, r *http.Request, sessionUser int64) error {
	var in struct {
		Token string `json:"token"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	tx, err := a.db.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	userID, err := useToken(r.Context(), tx, in.Token, verifyKind)
	if err != nil {
		return err
	}
	if userID != sessionUser {
		// rolled back, so the link still works for its own account
		return &problem{http.StatusForbidden, "This link belongs to another account. If you did not create it, use \"Forgot your password\" to take it over"}
	}
	if _, err := tx.Exec(r.Context(), `UPDATE users SET verified_at = coalesce(verified_at, now()) WHERE id = $1`, userID); err != nil {
		return err
	}
	if err := tx.Commit(r.Context()); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// forgot answers the same whether or not the address has an account.
func (a *App) forgot(w http.ResponseWriter, r *http.Request) error {
	var in credentials
	if err := decode(w, r, &in); err != nil {
		return err
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	var userID int64
	err := a.db.QueryRow(r.Context(), `SELECT id FROM users WHERE email = $1`, email).Scan(&userID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil {
		a.inBackground(userID, email, resetKind)
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

// reset sets a new password, signs out every device and, since the link proved
// the address, marks it verified.
func (a *App) reset(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	hash, err := hashPassword(in.Password)
	if err != nil {
		return err
	}
	tx, err := a.db.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	userID, err := useToken(r.Context(), tx, in.Token, resetKind)
	if err != nil {
		return err
	}
	// the user row is changed first: a sign-in with the old password then waits
	// for this transaction and finds the password changed
	var email string
	if err := tx.QueryRow(r.Context(), `UPDATE users SET password_hash = $2, verified_at = coalesce(verified_at, now())
		WHERE id = $1 RETURNING email`, userID, hash).Scan(&email); err != nil {
		return err
	}
	for _, query := range []string{
		`DELETE FROM sessions WHERE user_id = $1`,
		`DELETE FROM email_tokens WHERE user_id = $1`,
		`DELETE FROM oauth_states WHERE user_id = $1`,
	} {
		if _, err := tx.Exec(r.Context(), query, userID); err != nil {
			return err
		}
	}
	defer a.limit.forget(failureRule, accountFailureRule, email)
	if err := tx.Commit(r.Context()); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func hashPassword(password string) ([]byte, error) {
	if len(password) < 8 || len(password) > 72 {
		return nil, bad("Use a password of 8 to 72 characters")
	}
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
}

type failure struct {
	ID        int64
	Email     string
	Reason    string
	PublishAt time.Time
}

const noticeAttempts = 5

// notifyFailures mails the owner of each newly failed post. A message that
// cannot be sent is retried later and never holds back the others.
// ponytail: one notifier in one process; with several processes, claim rows first.
func (a *App) notifyFailures(ctx context.Context) error {
	rows, _ := a.db.Query(ctx, `SELECT p.id, u.email, p.reason, p.publish_at FROM posts p JOIN users u ON u.id = p.user_id
		WHERE p.status = 'failed' AND NOT p.notified AND p.finished_at > now() - interval '1 day'
		  AND p.notify_attempts < $1 AND (p.notify_after IS NULL OR p.notify_after <= now())
		  AND u.verified_at IS NOT NULL ORDER BY p.notify_after NULLS FIRST, p.id LIMIT 20`, noticeAttempts)
	failures, err := pgx.CollectRows(rows, pgx.RowToStructByPos[failure])
	if err != nil {
		return err
	}
	var problems []error
	for _, f := range failures {
		sent := a.mailer.Send(ctx, mail.Message{To: f.Email, Subject: "Bài đăng bị lỗi / A post failed - PostIn.one",
			Text: "Một bài hẹn lúc " + f.PublishAt.UTC().Format("2006-01-02 15:04 UTC") + " chưa đăng được.\nA post scheduled for that time was not published.\n\n" +
				f.Reason + "\n\nXem và đăng lại / Review and post again:\n" + a.cfg.BaseURL + "/app"})
		if sent != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		// record the outcome even during shutdown, or the message is sent twice
		record, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		_, err := a.db.Exec(record, `UPDATE posts SET notified = $2, notify_attempts = notify_attempts + 1,
			notify_after = now() + make_interval(mins => 5 << notify_attempts) WHERE id = $1`, f.ID, sent == nil)
		cancel()
		if err != nil {
			return err
		}
		problems = append(problems, sent)
	}
	return errors.Join(problems...)
}

// Notify sends failure notices until the context ends.
func (a *App) Notify(ctx context.Context) {
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		if err := a.notifyFailures(ctx); err != nil && ctx.Err() == nil {
			slog.Error("failure notices", "error", safe(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
