package app

// Integration tests against a real PostgreSQL. `make test` starts one.

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"postin.one/internal/mail"
	"postin.one/internal/platform"
	"postin.one/internal/secret"
)

type fake struct {
	starts, uploads, revokes atomic.Int32
	uploadErr, startErr      error
	status                   platform.Status
	afterStart               func()
	more                     []platform.Account
	accountErr               error
}

// outbox records mail instead of sending it.
type outbox struct {
	mu     sync.Mutex
	sent   []mail.Message
	err    error
	reject string // one address the server refuses
}

func (o *outbox) Send(_ context.Context, m mail.Message) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.err != nil {
		return o.err
	}
	if m.To == o.reject {
		return errors.New("550 refused")
	}
	o.sent = append(o.sent, m)
	return nil
}

func (o *outbox) count() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.sent)
}

// token returns the code in the last link of that kind sent to the address.
func (o *outbox) token(t *testing.T, to, kind string) string {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	for i := len(o.sent) - 1; i >= 0; i-- {
		if _, rest, ok := strings.Cut(o.sent[i].Text, "/"+kind+"#token="); ok && o.sent[i].To == to {
			return strings.Fields(rest)[0]
		}
	}
	t.Fatal("no " + kind + " link for " + to)
	return ""
}

func (f *fake) Name() string                   { return "fake" }
func (f *fake) AuthURL(state, _ string) string { return "https://platform.test/auth?state=" + state }
func (f *fake) Exchange(context.Context, string, string) ([]platform.Grant, error) {
	var grants []platform.Grant
	for _, account := range append([]platform.Account{{ID: "acc", Name: "Creator"}}, f.more...) {
		grants = append(grants, platform.Grant{Account: account,
			Token: platform.Token{Access: "plain-access", Refresh: "plain-refresh", ExpiresAt: time.Now().Add(time.Hour)}})
	}
	return grants, nil
}
func (f *fake) Account(context.Context, string) (platform.Account, error) {
	return platform.Account{ID: "acc", Name: "Renamed"}, f.accountErr
}
func (f *fake) Refresh(context.Context, string) (platform.Token, error) { return platform.Token{}, nil }
func (f *fake) Revoke(context.Context, string) error {
	f.revokes.Add(1)
	return errors.New("revoke is down")
}
func (f *fake) Options(context.Context, string) (json.RawMessage, error) { return []byte(`{}`), nil }
func (f *fake) Validate(context.Context, string, platform.Post) error    { return nil }
func (f *fake) Start(context.Context, string, platform.Post) (string, string, error) {
	f.starts.Add(1)
	if f.afterStart != nil {
		f.afterStart()
	}
	return "ref-1", "https://upload.test/secret", f.startErr
}
func (f *fake) Upload(context.Context, string, string, platform.Post) error {
	f.uploads.Add(1)
	return f.uploadErr
}
func (f *fake) Status(context.Context, string, string) (platform.Status, error) { return f.status, nil }

type env struct {
	t      *testing.T
	app    *App
	db     *pgxpool.Pool
	fake   *fake
	mail   *outbox
	server *httptest.Server
}

func setup(t *testing.T) *env {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err := db.Exec(ctx, `DROP TABLE IF EXISTS email_tokens, posts, media, channels, oauth_states, sessions, users CASCADE`); err != nil {
		t.Fatal(err)
	}
	box, err := secret.New(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	f := &fake{}
	sent := &outbox{}
	a, err := New(ctx, Config{MediaDir: t.TempDir(), WebDir: t.TempDir(), MaxVideo: 4096, Quota: 600, KeepDone: 24 * time.Hour, KeepFailed: 72 * time.Hour}, db, box, sent, f)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(a.Handler())
	t.Cleanup(server.Close)
	a.cfg.BaseURL = server.URL
	return &env{t, a, db, f, sent, server}
}

type client struct {
	env  *env
	http *http.Client
}

func (e *env) client(email string) *client {
	c := e.unverified(email)
	c.want(204, "POST", "/api/email/verify", map[string]any{"token": e.mail.token(e.t, email, verifyKind)}, nil)
	return c
}

func (e *env) unverified(email string) *client {
	jar, _ := cookiejar.New(nil)
	c := &client{e, &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	c.want(201, "POST", "/api/register", map[string]any{"email": email, "password": "password123", "is_adult": true}, nil)
	e.app.Wait()
	return c
}

func (c *client) send(status int, req *http.Request, out any) {
	c.env.t.Helper()
	res, err := c.http.Do(req)
	if err != nil {
		c.env.t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != status {
		c.env.t.Fatalf("%s %s: got %d, want %d: %s", req.Method, req.URL.Path, res.StatusCode, status, body)
	}
	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			c.env.t.Fatal(err)
		}
	}
}

func (c *client) want(status int, method, path string, in, out any) {
	c.env.t.Helper()
	raw, _ := json.Marshal(in)
	req, _ := http.NewRequest(method, c.env.server.URL+path, bytes.NewReader(raw))
	c.send(status, req, out)
}

// video builds a minimal MP4 of 10 seconds padded to roughly size bytes.
func video(size int) []byte {
	box := func(kind string, body []byte) []byte {
		out := binary.BigEndian.AppendUint32(nil, uint32(8+len(body)))
		return append(append(out, kind...), body...)
	}
	mvhd := make([]byte, 20)
	binary.BigEndian.PutUint32(mvhd[12:], 1)
	binary.BigEndian.PutUint32(mvhd[16:], 10)
	out := box("moov", box("mvhd", mvhd))
	return append(out, box("mdat", make([]byte, max(0, size-len(out)-8)))...)
}

func (c *client) upload(status int, content []byte) (id int64) {
	c.env.t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("file", "clip.mp4")
	part.Write(content)
	form.Close()
	req, _ := http.NewRequest("POST", c.env.server.URL+"/api/media", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	var out struct{ ID int64 }
	if status == 201 {
		c.send(status, req, &out)
	} else {
		c.send(status, req, nil)
	}
	return out.ID
}

func (c *client) connect() int64 {
	c.env.t.Helper()
	var link struct{ URL string }
	c.want(200, "POST", "/api/channels/connect/fake", nil, &link)
	_, state, _ := strings.Cut(link.URL, "state=")
	c.want(303, "GET", "/api/oauth/callback/fake?code=x&state="+state, nil, nil)
	connected := c.env.count(`SELECT count(*) FROM channels`)
	c.env.exec(`UPDATE channels SET name = 'untouched'`)
	c.want(303, "GET", "/api/oauth/callback/fake?code=x&state="+state, nil, nil) // single use
	if c.env.count(`SELECT count(*) FROM channels`) != connected || c.env.count(`SELECT count(*) FROM channels WHERE name <> 'untouched'`) != 0 {
		c.env.t.Fatal("a replayed link changed a channel")
	}
	var channels []channel
	c.want(200, "GET", "/api/channels", nil, &channels)
	return channels[0].ID
}

func (c *client) schedule(channelID, mediaID int64) int64 {
	c.env.t.Helper()
	var out post
	c.want(201, "POST", "/api/posts", map[string]any{"request_id": secret.Random(), "channel_id": channelID, "media_id": mediaID, "settings": map[string]any{}}, &out)
	return out.ID
}

func (e *env) run() {
	e.t.Helper()
	if _, err := e.app.RunOnce(context.Background()); err != nil && !errors.Is(err, errLeaseLost) && !errors.Is(err, context.Canceled) {
		e.t.Fatal(err)
	}
}

// due makes every waiting post due now and drops dead workers' leases.
func (e *env) due() {
	e.exec(`UPDATE posts SET next_run_at = now(), locked_until = NULL`)
}

func (e *env) exec(query string, args ...any) {
	e.t.Helper()
	if _, err := e.db.Exec(context.Background(), query, args...); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) status(id int64) (status, reason string) {
	e.t.Helper()
	if err := e.db.QueryRow(context.Background(), `SELECT status, reason FROM posts WHERE id = $1`, id).Scan(&status, &reason); err != nil {
		e.t.Fatal(err)
	}
	return
}

func (e *env) count(query string) (n int) {
	e.t.Helper()
	if err := e.db.QueryRow(context.Background(), query).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return
}

// A failed or canceled post keeps its video 3 days, a delivered one 24 hours,
// and a waiting one for good; the video goes once every post is past its time.
func TestExpireFailedAndMixed(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	media := c.upload(201, video(200))
	channel := c.connect()
	failed, done := c.schedule(channel, media), c.schedule(channel, media)
	videos := func() int {
		t.Helper()
		if err := e.app.expireMedia(context.Background()); err != nil {
			t.Fatal(err)
		}
		return e.count(`SELECT count(*) FROM media`)
	}
	set := func(id int64, status, age string) {
		e.exec(`UPDATE posts SET status = $2, finished_at = now() - $3::interval WHERE id = $1`, id, status, age)
	}

	set(failed, "failed", "80 hours")
	if videos() != 1 {
		t.Fatal("deleted a video that a waiting post needs")
	}
	set(done, "published", "25 hours")
	set(failed, "failed", "71 hours")
	if videos() != 1 {
		t.Fatal("deleted a video less than 3 days after its post failed")
	}
	set(failed, "canceled", "73 hours")
	if videos() != 0 {
		t.Fatal("kept a video whose posts are all over")
	}
}

// After a restore from a backup, which holds no videos, a post fails without
// reaching the platform.
func TestMissingVideoFile(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	id := c.schedule(c.connect(), c.upload(201, video(200)))
	files, _ := filepath.Glob(filepath.Join(e.app.cfg.MediaDir, "*", "*"))
	for _, f := range files {
		os.Remove(f)
	}
	e.run()
	if status, reason := e.status(id); status != "failed" || !strings.Contains(reason, "missing") {
		t.Fatal(status, reason)
	}
	if e.fake.starts.Load() != 0 {
		t.Fatal("reached the platform")
	}
}

func TestPublishAndExpire(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	media := c.upload(201, video(200))
	id := c.schedule(c.connect(), media)
	c.want(409, "DELETE", "/api/media/"+strconv.FormatInt(media, 10), nil, nil) // still needed

	e.run()
	e.due()
	e.run() // platform still processing
	e.fake.status = platform.Status{State: platform.Published}
	e.due()
	e.run()
	if status, reason := e.status(id); status != "published" {
		t.Fatal(status, reason)
	}
	if e.fake.starts.Load() != 1 || e.fake.uploads.Load() != 1 {
		t.Fatal("sent more than once")
	}

	if err := e.app.expireMedia(context.Background()); err != nil || e.count(`SELECT count(*) FROM media`) != 1 {
		t.Fatal("deleted a fresh video", err)
	}
	e.exec(`UPDATE posts SET finished_at = now() - interval '23 hours'`)
	if err := e.app.expireMedia(context.Background()); err != nil || e.count(`SELECT count(*) FROM media`) != 1 {
		t.Fatal("deleted a video before 24 hours", err)
	}
	e.exec(`UPDATE posts SET finished_at = now() - interval '25 hours'`)
	if err := e.app.expireMedia(context.Background()); err != nil || e.count(`SELECT count(*) FROM media`) != 0 {
		t.Fatal("kept an expired video", err)
	}
	if left, _ := filepath.Glob(filepath.Join(e.app.cfg.MediaDir, "*", "*")); len(left) != 0 {
		t.Fatal("files left", left)
	}
}

// The worker dies right after the upload started: nothing is ever sent again.
func TestNoDuplicateAfterCrash(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	id := c.schedule(c.connect(), c.upload(201, video(200)))
	e.fake.uploadErr = errors.New("connection lost")
	e.run()
	for range 3 {
		e.due()
		e.run()
	}
	if e.fake.starts.Load() != 1 || e.fake.uploads.Load() != 1 {
		t.Fatalf("starts %d, uploads %d", e.fake.starts.Load(), e.fake.uploads.Load())
	}
	e.exec(`UPDATE posts SET started_at = now() - interval '2 hours'`)
	e.due()
	e.run()
	if status, reason := e.status(id); status != "failed" || reason != uncertain {
		t.Fatal(status, reason)
	}
}

// The lease is lost between Start and saving the reference: no content leaves.
func TestNothingSentWithoutSavedReference(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	c.schedule(c.connect(), c.upload(201, video(200)))
	e.fake.afterStart = func() { e.exec(`UPDATE posts SET lease = 'someone-else'`) }
	e.run()
	if e.fake.uploads.Load() != 0 {
		t.Fatal("uploaded without owning the post")
	}
}

func TestOnlyOneWorkerClaims(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	c.schedule(c.connect(), c.upload(201, video(200)))
	results := make(chan bool, 8)
	for range 8 {
		go func() {
			j, err := e.app.claim(context.Background())
			results <- err == nil && j != nil
		}()
	}
	claimed := 0
	for range 8 {
		if <-results {
			claimed++
		}
	}
	if claimed != 1 {
		t.Fatal("claimed by", claimed)
	}
}

func TestTemporaryErrorsStop(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	id := c.schedule(c.connect(), c.upload(201, video(200)))
	e.fake.startErr = errors.New("503")
	for range startAttempts + 2 {
		e.due()
		e.run()
	}
	if status, _ := e.status(id); status != "failed" || e.fake.starts.Load() != startAttempts || e.fake.uploads.Load() != 0 {
		t.Fatal(status, e.fake.starts.Load())
	}
}

func TestDisconnectAndDeleteAccount(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	channelID := c.connect()
	id := c.schedule(channelID, c.upload(201, video(200)))

	var access, refresh []byte
	if err := e.db.QueryRow(context.Background(), `SELECT access_token, refresh_token FROM channels`).Scan(&access, &refresh); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(access, []byte("plain-access")) || bytes.Contains(refresh, []byte("plain-refresh")) {
		t.Fatal("token stored in clear")
	}
	// revoking fails on purpose: the tokens must go anyway
	c.want(204, "DELETE", "/api/channels/"+strconv.FormatInt(channelID, 10), nil, nil)
	if e.count(`SELECT count(*) FROM channels`) != 0 || e.fake.revokes.Load() != 1 {
		t.Fatal("channel kept")
	}
	if status, _ := e.status(id); status != "canceled" {
		t.Fatal(status)
	}

	c.want(403, "DELETE", "/api/me", map[string]string{"password": "wrong-password"}, nil)
	c.want(204, "DELETE", "/api/me", map[string]string{"password": "password123"}, nil)
	if n := e.count(`SELECT (SELECT count(*) FROM users) + (SELECT count(*) FROM posts) + (SELECT count(*) FROM media) + (SELECT count(*) FROM sessions)`); n != 0 {
		t.Fatal("rows left", n)
	}
	if left, _ := filepath.Glob(filepath.Join(e.app.cfg.MediaDir, "*", "*")); len(left) != 0 {
		t.Fatal("files left", left)
	}
}

func TestIsolationAndLimits(t *testing.T) {
	e := setup(t)
	alice, bob := e.client("a@example.test"), e.client("b@example.test")
	channelID, media := alice.connect(), alice.upload(201, video(200))
	id := alice.schedule(channelID, media)

	suffix := strconv.FormatInt(media, 10)
	bob.want(404, "GET", "/api/media/"+suffix+"/file", nil, nil)
	bob.want(409, "DELETE", "/api/media/"+suffix, nil, nil)
	bob.want(404, "GET", "/api/channels/"+strconv.FormatInt(channelID, 10)+"/options", nil, nil)
	bob.want(404, "DELETE", "/api/channels/"+strconv.FormatInt(channelID, 10), nil, nil)
	bob.want(409, "DELETE", "/api/posts/"+strconv.FormatInt(id, 10), nil, nil)
	bob.want(400, "POST", "/api/posts", map[string]any{"request_id": "b1", "channel_id": channelID, "media_id": media, "settings": map[string]any{}}, nil)
	bobMedia := bob.upload(201, video(200))
	bob.want(404, "POST", "/api/posts", map[string]any{"request_id": "b2", "channel_id": channelID, "media_id": bobMedia, "settings": map[string]any{}}, nil)
	var posts []post
	bob.want(200, "GET", "/api/posts", nil, &posts)
	if len(posts) != 0 {
		t.Fatal("bob sees alice's posts")
	}

	alice.upload(400, []byte("not a video"))
	alice.upload(413, video(5000)) // over the file limit
	alice.upload(201, video(300))
	alice.upload(413, video(200)) // over the quota of 600
	if left, _ := filepath.Glob(filepath.Join(e.app.cfg.MediaDir, "*", "upload-*")); len(left) != 0 {
		t.Fatal("temporary files left", left)
	}

	// a request coming from another site is refused
	req, _ := http.NewRequest("POST", e.server.URL+"/api/logout", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	alice.send(403, req, nil)
}

func TestRepeatedRequestCreatesOnePost(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	in := map[string]any{"request_id": "same", "channel_id": c.connect(), "media_id": c.upload(201, video(200)), "settings": map[string]any{}}
	var first, second post
	c.want(201, "POST", "/api/posts", in, &first)
	c.want(200, "POST", "/api/posts", in, &second)
	if first.ID != second.ID || e.count(`SELECT count(*) FROM posts`) != 1 {
		t.Fatal("created twice")
	}
	in["caption"] = "changed after the first answer was lost"
	c.want(409, "POST", "/api/posts", in, nil)
	c.want(200, "GET", "/api/posts/"+strconv.FormatInt(first.ID, 10), nil, nil)

	// scheduled for tomorrow, answer lost, then "post now": not the same request
	later := map[string]any{"request_id": "later", "channel_id": in["channel_id"], "media_id": in["media_id"], "settings": map[string]any{}, "publish_at": time.Now().Add(24 * time.Hour)}
	c.want(201, "POST", "/api/posts", later, nil)
	delete(later, "publish_at")
	c.want(409, "POST", "/api/posts", later, nil)
	e.client("b@example.test").want(404, "GET", "/api/posts/"+strconv.FormatInt(first.ID, 10), nil, nil)
}

// Deleting a video must wait for a post that is being inserted for it.
func TestDeleteWaitsForScheduling(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	channelID, mediaID := c.connect(), c.upload(201, video(200))
	ctx := context.Background()
	tx, err := e.db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO posts (user_id, request_id, channel_id, media_id, caption, settings, publish_at, next_run_at)
		VALUES (1, 'r', $1, $2, '', '{}', now(), now())`, channelID, mediaID); err != nil {
		t.Fatal(err)
	}
	result := make(chan bool)
	go func() {
		deleted, err := e.app.dropMedia(ctx, mediaID, 1,
			`SELECT NOT EXISTS (SELECT 1 FROM posts WHERE media_id = $1 AND status IN ('scheduled','publishing'))`)
		result <- deleted || err != nil
	}()
	time.Sleep(300 * time.Millisecond)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if <-result {
		t.Fatal("deleted a video that a new post uses")
	}
}

func TestCancelWhileStartingSendsNothing(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	id := c.schedule(c.connect(), c.upload(201, video(200)))
	e.fake.afterStart = func() { c.want(204, "DELETE", "/api/posts/"+strconv.FormatInt(id, 10), nil, nil) }
	e.run()
	if status, _ := e.status(id); status != "canceled" || e.fake.uploads.Load() != 0 {
		t.Fatal(status, e.fake.uploads.Load())
	}
}

func TestDisconnectSurvivesCallerLeaving(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	id := c.connect()
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	if err := e.app.removeChannel(gone, 1, id, nil); err != nil || e.count(`SELECT count(*) FROM channels`) != 0 {
		t.Fatal("tokens kept", err)
	}
}

func TestSweepOrphans(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	c.upload(201, video(200))
	orphan := filepath.Join(e.app.cfg.MediaDir, "1", "upload-dead")
	if err := os.WriteFile(orphan, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * orphanAge)
	files, _ := filepath.Glob(filepath.Join(e.app.cfg.MediaDir, "*", "*"))
	for _, f := range files {
		os.Chtimes(f, old, old)
	}
	if err := e.app.sweepOrphans(context.Background()); err != nil {
		t.Fatal(err)
	}
	if left, _ := filepath.Glob(filepath.Join(e.app.cfg.MediaDir, "*", "*")); len(left) != 1 || left[0] == orphan {
		t.Fatal(left)
	}
}

func TestEditWaitingPostAndServeWeb(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	id := c.schedule(c.connect(), c.upload(201, video(200)))
	url := "/api/posts/" + strconv.FormatInt(id, 10)
	at := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	var out post
	c.want(200, "PUT", url, map[string]any{"caption": "new", "settings": map[string]any{}, "publish_at": at}, &out)
	if out.Caption != "new" || !out.PublishAt.Equal(at) {
		t.Fatal(out)
	}
	if busy, _ := e.app.RunOnce(context.Background()); busy {
		t.Fatal("published before the new time")
	}
	e.client("b@example.test").want(409, "PUT", url, map[string]any{"settings": map[string]any{}}, nil)
	e.exec(`UPDATE posts SET status = 'publishing'`)
	c.want(409, "PUT", url, map[string]any{"settings": map[string]any{}}, nil)

	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<app>"), 0o600)
	os.WriteFile(filepath.Join(filepath.Dir(dir), "outside"), []byte("secret"), 0o600)
	for _, p := range []string{"/", "/privacy", "/app/calendar", "/../outside"} {
		w := httptest.NewRecorder()
		web(dir, "http://x").ServeHTTP(w, httptest.NewRequest("GET", "http://x"+p, nil))
		if strings.Contains(w.Body.String(), "secret") {
			t.Fatal("served a file outside the web directory")
		}
	}
	c.want(404, "GET", "/api/nothing", nil, nil)
}

func TestEmailVerification(t *testing.T) {
	e := setup(t)
	c := e.unverified("a@example.test")
	c.want(403, "POST", "/api/channels/connect/fake", nil, nil)
	c.upload(403, video(200))
	token := e.mail.token(t, "a@example.test", verifyKind)
	c.want(400, "POST", "/api/password/reset", map[string]any{"token": token, "password": "password456"}, nil) // wrong kind
	c.want(204, "POST", "/api/email/verify", map[string]any{"token": token}, nil)
	c.want(400, "POST", "/api/email/verify", map[string]any{"token": token}, nil) // single use
	c.upload(201, video(200))

	e.unverified("old@example.test")
	e.exec(`UPDATE users SET created_at = now() - interval '3 days'`)
	done, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	e.app.Clean(done)
	if e.count(`SELECT count(*) FROM users`) != 1 {
		t.Fatal("kept an unconfirmed account, or removed a confirmed one")
	}
}

func TestPasswordReset(t *testing.T) {
	e := setup(t)
	stolen := e.unverified("a@example.test")
	e.exec(`UPDATE email_tokens SET created_at = now() - interval '1 hour'`)
	anyone := &client{e, &http.Client{}}

	before := e.mail.count()
	anyone.want(202, "POST", "/api/password/forgot", map[string]any{"email": "nobody@example.test"}, nil)
	anyone.want(202, "POST", "/api/password/forgot", map[string]any{"email": "A@Example.test "}, nil)
	e.app.Wait()
	anyone.want(202, "POST", "/api/password/forgot", map[string]any{"email": "a@example.test"}, nil) // too soon
	e.app.Wait()
	if e.mail.count() != before+1 {
		t.Fatal("sent", e.mail.count()-before)
	}
	token := e.mail.token(t, "a@example.test", resetKind)
	anyone.want(400, "POST", "/api/password/reset", map[string]any{"token": token, "password": "short"}, nil)
	anyone.want(204, "POST", "/api/password/reset", map[string]any{"token": token, "password": "new-password-1"}, nil)
	anyone.want(400, "POST", "/api/password/reset", map[string]any{"token": token, "password": "new-password-2"}, nil)
	stolen.want(401, "GET", "/api/me", nil, nil) // every device is signed out
	anyone.want(401, "POST", "/api/login", map[string]any{"email": "a@example.test", "password": "password123"}, nil)
	anyone.want(200, "POST", "/api/login", map[string]any{"email": "a@example.test", "password": "new-password-1"}, nil)
	if e.count(`SELECT count(*) FROM users WHERE verified_at IS NOT NULL`) != 1 {
		t.Fatal("the link proved the address")
	}
}

func TestFailureNotice(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	c.schedule(c.connect(), c.upload(201, video(200)))
	e.fake.startErr = &platform.Rejected{Reason: "TikTok said no"}
	e.run()
	before := e.mail.count()
	e.mail.err = errors.New("mail server down")
	if err := e.app.notifyFailures(context.Background()); err == nil {
		t.Fatal("expected the send error")
	}
	e.mail.err = nil
	e.exec(`UPDATE posts SET notify_after = now()`)
	for range 2 {
		if err := e.app.notifyFailures(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if e.mail.count() != before+1 || !strings.Contains(e.mail.sent[before].Text, "TikTok said no") {
		t.Fatal("expected exactly one notice")
	}
}

func TestSignupLimitAndFullDisk(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	e.app.cfg.MinFree = 1 << 60
	c.upload(507, video(200))
	anyone := &client{e, &http.Client{}}
	for i := range signupRule.max {
		status := 201
		if i == signupRule.max-1 {
			status = 429
		}
		anyone.want(status, "POST", "/api/register", map[string]any{"email": strconv.Itoa(i) + "@example.test", "password": "password123", "is_adult": true}, nil)
	}
	e.app.Wait()
}

// Someone registers another person's address: the owner clicking the mailed
// link must not hand the account to whoever chose its password.
func TestOnlyTheAccountCanVerify(t *testing.T) {
	e := setup(t)
	attacker := e.unverified("victim@example.test")
	token := e.mail.token(t, "victim@example.test", verifyKind)
	visitor := &client{e, &http.Client{}}
	visitor.want(401, "POST", "/api/email/verify", map[string]any{"token": token}, nil)
	e.client("someone@example.test").want(403, "POST", "/api/email/verify", map[string]any{"token": token}, nil)
	attacker.want(403, "POST", "/api/channels/connect/fake", nil, nil)
	attacker.want(204, "POST", "/api/email/verify", map[string]any{"token": token}, nil) // still usable by its account
}

func TestOldPasswordCannotOpenASession(t *testing.T) {
	e := setup(t)
	e.client("a@example.test")
	var old []byte
	if err := e.db.QueryRow(context.Background(), `SELECT password_hash FROM users`).Scan(&old); err != nil {
		t.Fatal(err)
	}
	e.exec(`UPDATE users SET password_hash = 'changed'`)
	if err := e.app.startSession(context.Background(), httptest.NewRecorder(), 1, old); !errors.Is(err, errWrongLogin) {
		t.Fatal(err)
	}
}

// A database from before verification keeps all its accounts.
func TestUpgradeKeepsOldAccounts(t *testing.T) {
	e := setup(t)
	e.exec(`ALTER TABLE users DROP COLUMN verified_at`)
	e.exec(`INSERT INTO users (email, password_hash, created_at) VALUES ('old@example.test', 'x', now() - interval '30 days')`)
	e.exec(schema)
	e.exec(schema) // and running it again changes nothing
	done, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	e.app.Clean(done)
	if e.count(`SELECT count(*) FROM users WHERE verified_at IS NOT NULL`) != 1 {
		t.Fatal("the old account is gone or unverified")
	}
	e.exec(`INSERT INTO users (email, password_hash) VALUES ('new@example.test', 'x')`)
	if e.count(`SELECT count(*) FROM users WHERE verified_at IS NULL`) != 1 {
		t.Fatal("new accounts must start unverified")
	}
}

func TestParallelResendSendsOnce(t *testing.T) {
	e := setup(t)
	c := e.unverified("a@example.test")
	e.exec(`UPDATE email_tokens SET created_at = now() - interval '1 hour'`)
	before := e.mail.count()
	var group sync.WaitGroup
	for range 30 {
		group.Go(func() { c.want(202, "POST", "/api/email/resend", nil, nil) })
	}
	group.Wait()
	e.app.Wait()
	if sent := e.mail.count() - before; sent != 1 {
		t.Fatal("sent", sent)
	}
}

func TestOneBadAddressDoesNotBlockNotices(t *testing.T) {
	e := setup(t)
	e.fake.startErr = &platform.Rejected{Reason: "no"}
	for _, email := range []string{"bad@example.test", "good@example.test"} {
		c := e.client(email)
		c.schedule(c.connect(), c.upload(201, video(200)))
		e.run()
	}
	before := e.mail.count()
	e.mail.reject = "bad@example.test"
	for range 3 {
		e.app.notifyFailures(context.Background())
	}
	if e.mail.count() != before+1 || e.count(`SELECT notify_attempts FROM posts ORDER BY id LIMIT 1`) != 1 {
		t.Fatal("the second notice did not go out, or the bad one was retried at once")
	}
}

func TestClientAddressAndLogs(t *testing.T) {
	a := &App{cfg: Config{ClientIPHeader: "X-Real-IP"}}
	request := httptest.NewRequest("GET", "http://x/", nil)
	request.RemoteAddr = "[2001:db8:1:2:aaaa::1]:9"
	if got := a.clientAddress(request); got != "2001:db8:1:2::/64" {
		t.Fatal(got)
	}
	request.Header.Set("X-Real-IP", "203.0.113.7")
	if got := a.clientAddress(request); got != "203.0.113.7" {
		t.Fatal(got)
	}
	request.Header.Set("X-Real-IP", "1.2.3.4, 203.0.113.7")
	if got := a.clientAddress(request); got != "2001:db8:1:2::/64" {
		t.Fatal("trusted a list", got)
	}
	if got := safe(errors.New("550 <someone@example.test>: rejected")); strings.Contains(got, "someone") {
		t.Fatal(got)
	}
}

func TestOneAuthorizationCanAddSeveralAccounts(t *testing.T) {
	e := setup(t)
	e.fake.more = []platform.Account{{ID: "second", Name: "Second page"}}
	c := e.client("a@example.test")
	c.connect()
	if e.count(`SELECT count(*) FROM channels`) != 2 {
		t.Fatal("expected both accounts")
	}
}

// A shared link is finished by someone else, in a browser with no session, and
// adds the channel to the account that made the link, once.
func TestSharedConnectionLink(t *testing.T) {
	e := setup(t)
	alice, bob := e.client("a@example.test"), e.client("b@example.test")
	stranger := &client{e, &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	finish := func(c *client, state string) string {
		t.Helper()
		res, err := c.http.Get(e.server.URL + "/api/oauth/callback/fake?code=x&state=" + state)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		_, page, _ := strings.Cut(res.Header.Get("Location"), e.server.URL)
		return page
	}
	state := func(c *client, path string) string {
		t.Helper()
		var link struct{ URL, Link string }
		c.want(200, "POST", path, nil, &link)
		_, s, _ := strings.Cut(link.URL, "state=")
		return s
	}

	// a link for this browser only works for its own user
	own := state(alice, "/api/channels/connect/fake")
	stranger.want(404, "GET", "/api/connect/"+own, nil, nil)
	if page := finish(stranger, own); page != "/connect?connect=error" {
		t.Fatal(page)
	}
	if page := finish(bob, own); page != "/app/channels?connect=error" || e.count(`SELECT count(*) FROM channels`) != 0 {
		t.Fatal("another user finished a link that was not shared", page)
	}

	var link struct{ URL, Link string }
	alice.want(200, "POST", "/api/channels/connect/fake?share=1", nil, &link)
	shared, ok := strings.CutPrefix(link.Link, e.server.URL+"/connect#")
	if !ok || !strings.HasSuffix(link.URL, shared) {
		t.Fatal(link)
	}
	var info struct{ Platform, Owner, URL string }
	stranger.want(200, "GET", "/api/connect/"+shared, nil, &info)
	if info.Platform != "fake" || info.Owner != "a@example.test" || info.URL != link.URL {
		t.Fatal(info)
	}
	if page := finish(stranger, shared); page != "/connect?connect=ok" ||
		e.count(`SELECT count(*) FROM channels c JOIN users u ON u.id = c.user_id WHERE u.email = 'a@example.test'`) != 1 {
		t.Fatal("the channel did not join the account that shared the link", page)
	}
	if page := finish(stranger, shared); page != "/connect?connect=error" {
		t.Fatal("a shared link worked twice", page)
	}
	stranger.want(404, "GET", "/api/connect/"+shared, nil, nil)

	// the owner opening their own shared link goes back to the app
	if page := finish(alice, state(alice, "/api/channels/connect/fake?share=1")); page != "/app/channels?connect=ok" {
		t.Fatal(page)
	}
	expired := state(alice, "/api/channels/connect/fake?share=1")
	e.exec(`UPDATE oauth_states SET expires_at = now() - interval '1 second'`)
	stranger.want(404, "GET", "/api/connect/"+expired, nil, nil)
}

// Only proof of revocation deletes a channel; a doubtful failure never does.
func TestRevokedAccessIsDeleted(t *testing.T) {
	e := setup(t)
	c := e.client("a@example.test")
	id := c.schedule(c.connect(), c.upload(201, video(200)))
	check := func() {
		t.Helper()
		e.exec(`UPDATE channels SET checked_at = now() - interval '8 days'`)
		if err := e.app.checkChannels(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	e.fake.accountErr = &platform.Rejected{Reason: "temporarily refused"}
	check()
	if e.count(`SELECT count(*) FROM channels`) != 1 {
		t.Fatal("deleted on a doubtful error")
	}
	e.fake.accountErr = nil
	check()
	if e.count(`SELECT count(*) FROM channels WHERE name = 'Renamed' AND checked_at > now() - interval '1 minute'`) != 1 {
		t.Fatal("did not refresh the account")
	}
	e.fake.accountErr = fmt.Errorf("%w: gone", platform.ErrRevoked)
	check()
	if status, _ := e.status(id); status != "failed" || e.count(`SELECT count(*) FROM channels`) != 0 {
		t.Fatal("kept a revoked channel, or the owner will not be told", status)
	}
}

func TestStaleAndSharedChannels(t *testing.T) {
	e := setup(t)
	alice, bob := e.client("a@example.test"), e.client("b@example.test")
	first := alice.connect()
	bob.want(200, "POST", "/api/channels/connect/fake", nil, nil)
	e.exec(`INSERT INTO channels (user_id, platform, account_id, name, access_token, refresh_token, expires_at)
		SELECT 2, platform, account_id, name, access_token, refresh_token, expires_at FROM channels WHERE id = $1`, first)

	// the same account is still used by someone else: nothing is revoked remotely
	alice.want(204, "DELETE", "/api/channels/"+strconv.FormatInt(first, 10), nil, nil)
	if e.fake.revokes.Load() != 0 {
		t.Fatal("revoked an account another user still uses")
	}

	var id int64
	if err := e.db.QueryRow(context.Background(), `SELECT id FROM channels`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	// reconnected while it was being checked: the new connection stays
	if err := e.app.removeChannel(context.Background(), 2, id, []byte("the token that was checked")); err != nil {
		t.Fatal(err)
	}
	if e.count(`SELECT count(*) FROM channels`) != 1 {
		t.Fatal("deleted a connection that changed during the check")
	}

	// failing for a month without any confirmation
	e.fake.accountErr = errors.New("503")
	for _, age := range []string{"20 days", "30 days"} {
		e.exec(`UPDATE channels SET checked_at = now() - interval '8 days', confirmed_at = now() - $1::interval`, age)
		if err := e.app.checkChannels(context.Background()); err != nil {
			t.Fatal(err)
		}
		if kept := e.count(`SELECT count(*) FROM channels`); kept != map[string]int{"20 days": 1, "30 days": 0}[age] {
			t.Fatal(age, kept)
		}
	}
}
