// Package tiktok implements Login Kit and the Content Posting API.
package tiktok

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf16"

	"postin.one/internal/platform"
)

const (
	apiBase  = "https://open.tiktokapis.com"
	authBase = "https://www.tiktok.com/v2/auth/authorize/"
	scopes   = "user.info.basic,video.publish,video.upload"

	// Chunk limits from the media transfer guide.
	chunkSize   = 10 << 20
	singleChunk = 64 << 20

	maxCaption = 2200
	apiTimeout = 30 * time.Second
	// one chunk on a slow line
	uploadTimeout = 10 * time.Minute
)

type TikTok struct {
	Key, Secret string
	HTTP        *http.Client
	Base        string // overridden by tests
	RetryWait   time.Duration
}

func New(key, secret string) *TikTok {
	return &TikTok{Key: key, Secret: secret, Base: apiBase, RetryWait: 2 * time.Second, HTTP: &http.Client{Timeout: uploadTimeout}}
}

func (t *TikTok) Name() string { return "tiktok" }

func (t *TikTok) AuthURL(state, redirectURI string) string {
	return authBase + "?" + url.Values{
		"client_key": {t.Key}, "redirect_uri": {redirectURI}, "state": {state},
		"response_type": {"code"}, "scope": {scopes},
		// always show the page, so that people see which account they are
		// connecting instead of being sent straight back with the last one
		"disable_auto_auth": {"1"},
	}.Encode()
}

type tokenResponse struct {
	Access    string `json:"access_token"`
	Refresh   string `json:"refresh_token"`
	ExpiresIn int    `json:"expires_in"`
	OpenID    string `json:"open_id"`
	Scope     string `json:"scope"`
	Error     string `json:"error"`
}

func (t *TikTok) form(ctx context.Context, path string, values url.Values, out any) error {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	values.Set("client_key", t.Key)
	values.Set("client_secret", t.Secret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.Base+path, strings.NewReader(values.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := t.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("tiktok: HTTP %d", res.StatusCode)
	}
	if out == nil {
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("tiktok: HTTP %d", res.StatusCode)
		}
		return nil
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out)
}

func (t *TikTok) token(ctx context.Context, values url.Values) (tokenResponse, platform.Token, error) {
	var res tokenResponse
	if err := t.form(ctx, "/v2/oauth/token/", values, &res); err != nil {
		return res, platform.Token{}, err
	}
	// the documented answer for a refresh token that no longer works
	if res.Error == "invalid_grant" && values.Get("grant_type") == "refresh_token" {
		return res, platform.Token{}, fmt.Errorf("%w: %w", platform.ErrRevoked,
			&platform.Rejected{Reason: "TikTok access ended, connect the account again"})
	}
	if res.Error != "" || res.Access == "" {
		return res, platform.Token{}, &platform.Rejected{Reason: "TikTok refused the authorization, connect the account again"}
	}
	return res, platform.Token{
		Access: res.Access, Refresh: res.Refresh,
		ExpiresAt: time.Now().Add(time.Duration(res.ExpiresIn) * time.Second),
	}, nil
}

func (t *TikTok) Exchange(ctx context.Context, code, redirectURI string) ([]platform.Grant, error) {
	res, token, err := t.token(ctx, url.Values{
		"code": {code}, "grant_type": {"authorization_code"}, "redirect_uri": {redirectURI},
	})
	if err != nil {
		return nil, err
	}
	granted := strings.Split(res.Scope, ",")
	for _, scope := range strings.Split(scopes, ",") {
		if !slices.Contains(granted, scope) {
			return nil, &platform.Rejected{Reason: "Allow every requested TikTok permission to connect the account"}
		}
	}
	account, err := t.Account(ctx, token.Access)
	if err != nil {
		return nil, err
	}
	account.ID = res.OpenID
	return []platform.Grant{{Token: token, Account: account}}, nil
}

func (t *TikTok) Account(ctx context.Context, accessToken string) (platform.Account, error) {
	var info struct {
		User struct {
			ID     string `json:"open_id"`
			Name   string `json:"display_name"`
			Avatar string `json:"avatar_url"`
		} `json:"user"`
	}
	err := t.api(ctx, http.MethodGet, "/v2/user/info/?fields=open_id,display_name,avatar_url", accessToken, nil, &info)
	return platform.Account{ID: info.User.ID, Name: info.User.Name, Avatar: info.User.Avatar}, err
}

func (t *TikTok) Refresh(ctx context.Context, refreshToken string) (platform.Token, error) {
	_, token, err := t.token(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshToken}})
	return token, err
}

func (t *TikTok) Revoke(ctx context.Context, accessToken string) error {
	return t.form(ctx, "/v2/oauth/revoke/", url.Values{"token": {accessToken}}, nil)
}

// api calls a JSON endpoint and unwraps the {data, error} envelope.
func (t *TikTok) api(ctx context.Context, method, path, accessToken string, in, out any) error {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, t.Base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	res, err := t.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var envelope struct {
		Data  json.RawMessage `json:"data"`
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	decodeErr := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&envelope)
	code := envelope.Error.Code
	switch {
	case res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests || code == "rate_limit_exceeded":
		return fmt.Errorf("tiktok: HTTP %d %s", res.StatusCode, code)
	case decodeErr != nil:
		return fmt.Errorf("tiktok: unreadable answer, HTTP %d", res.StatusCode)
	case code != "" && code != "ok":
		return &platform.Rejected{Reason: fmt.Sprintf("TikTok: %s (%s)", envelope.Error.Message, code)}
	case res.StatusCode != http.StatusOK:
		return fmt.Errorf("tiktok: HTTP %d", res.StatusCode)
	case out == nil:
		return nil
	}
	return json.Unmarshal(envelope.Data, out)
}

type creatorInfo struct {
	Nickname        string   `json:"creator_nickname"`
	Username        string   `json:"creator_username"`
	Avatar          string   `json:"creator_avatar_url"`
	PrivacyOptions  []string `json:"privacy_level_options"`
	CommentDisabled bool     `json:"comment_disabled"`
	DuetDisabled    bool     `json:"duet_disabled"`
	StitchDisabled  bool     `json:"stitch_disabled"`
	MaxDuration     float64  `json:"max_video_post_duration_sec"`
}

func (t *TikTok) creator(ctx context.Context, accessToken string) (creatorInfo, error) {
	var info creatorInfo
	err := t.api(ctx, http.MethodPost, "/v2/post/publish/creator_info/query/", accessToken, nil, &info)
	return info, err
}

func (t *TikTok) Options(ctx context.Context, accessToken string) (json.RawMessage, error) {
	info, err := t.creator(ctx, accessToken)
	if err != nil {
		return nil, err
	}
	return json.Marshal(info)
}

// Settings are the choices the user makes on the post form. Nothing here has a
// default that publishes: an empty privacy level or mode is rejected.
type Settings struct {
	Mode           string `json:"mode"` // "direct" or "inbox"
	Privacy        string `json:"privacy_level"`
	Comment        bool   `json:"allow_comment"`
	Duet           bool   `json:"allow_duet"`
	Stitch         bool   `json:"allow_stitch"`
	Disclose       bool   `json:"disclose"`
	YourBrand      bool   `json:"your_brand"`
	BrandedContent bool   `json:"branded_content"`
	AIGenerated    bool   `json:"ai_generated"`
	Consent        bool   `json:"consent"`
}

func parse(raw json.RawMessage) (Settings, error) {
	var s Settings
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&s); err != nil {
		return s, &platform.Rejected{Reason: "The TikTok settings are not valid"}
	}
	return s, nil
}

// check applies the content sharing guidelines to the user's choices.
func check(s Settings, info creatorInfo, post platform.Post) error {
	reject := func(reason string) error { return &platform.Rejected{Reason: reason} }
	switch {
	case !s.Consent:
		return reject("Agree to TikTok's Music Usage Confirmation before posting")
	case s.Mode != "direct" && s.Mode != "inbox":
		return reject("Choose how to send the video to TikTok")
	case post.Media.Duration > info.MaxDuration:
		return reject(fmt.Sprintf("This account accepts videos up to %.0f seconds", info.MaxDuration))
	}
	// An inbox upload is finished inside TikTok, which asks for the rest there.
	if s.Mode == "inbox" {
		return nil
	}
	switch {
	case len(utf16.Encode([]rune(post.Caption))) > maxCaption:
		return reject(fmt.Sprintf("The caption is longer than %d characters", maxCaption))
	case !slices.Contains(info.PrivacyOptions, s.Privacy):
		return reject("Choose who can see this video")
	case s.Comment && info.CommentDisabled:
		return reject("Comments are turned off for this account")
	case s.Duet && info.DuetDisabled:
		return reject("Duet is turned off for this account")
	case s.Stitch && info.StitchDisabled:
		return reject("Stitch is turned off for this account")
	case s.Disclose && !s.YourBrand && !s.BrandedContent:
		return reject("Choose Your brand, Branded content, or both")
	case !s.Disclose && (s.YourBrand || s.BrandedContent):
		return reject("Turn on content disclosure to label promotional content")
	case s.BrandedContent && s.Privacy == "SELF_ONLY":
		return reject("Branded content visibility cannot be set to private")
	}
	return nil
}

func (t *TikTok) Validate(ctx context.Context, accessToken string, post platform.Post) error {
	s, err := parse(post.Settings)
	if err != nil {
		return err
	}
	info, err := t.creator(ctx, accessToken)
	if err != nil {
		return err
	}
	return check(s, info, post)
}

// chunks follows the transfer guide: total = size / chunk size rounded down,
// and the last chunk takes the remainder.
func chunks(size int64) (each, total int64) {
	if size <= singleChunk {
		return size, 1
	}
	return chunkSize, size / chunkSize
}

func (t *TikTok) Start(ctx context.Context, accessToken string, post platform.Post) (string, string, error) {
	s, err := parse(post.Settings)
	if err != nil {
		return "", "", err
	}
	each, total := chunks(post.Media.Size)
	body := map[string]any{"source_info": map[string]any{
		"source": "FILE_UPLOAD", "video_size": post.Media.Size, "chunk_size": each, "total_chunk_count": total,
	}}
	path := "/v2/post/publish/inbox/video/init/"
	if s.Mode == "direct" {
		path = "/v2/post/publish/video/init/"
		body["post_info"] = map[string]any{
			"title": post.Caption, "privacy_level": s.Privacy,
			"disable_comment": !s.Comment, "disable_duet": !s.Duet, "disable_stitch": !s.Stitch,
			"brand_organic_toggle": s.YourBrand, "brand_content_toggle": s.BrandedContent,
			"is_aigc": s.AIGenerated,
		}
	}
	var out struct {
		ID  string `json:"publish_id"`
		URL string `json:"upload_url"`
	}
	if err := t.api(ctx, http.MethodPost, path, accessToken, body, &out); err != nil {
		return "", "", err
	}
	if out.ID == "" || out.URL == "" {
		return "", "", errors.New("tiktok: init returned no publish id")
	}
	return out.ID, out.URL, nil
}

func (t *TikTok) Upload(ctx context.Context, _, uploadURL string, post platform.Post) error {
	media := post.Media
	file, err := media.Open()
	if err != nil {
		return err
	}
	defer file.Close()
	each, total := chunks(media.Size)
	for i := range total {
		start, length := i*each, each
		if i == total-1 {
			length = media.Size - start
		}
		if err := t.putChunk(ctx, uploadURL, file, start, length, media.Size); err != nil {
			return fmt.Errorf("tiktok: chunk %d of %d: %w", i+1, total, err)
		}
	}
	return nil
}

const chunkAttempts = 3

// putChunk retries one chunk on the same upload link, as the guide asks for
// server errors. Resending a chunk never creates another publication.
func (t *TikTok) putChunk(ctx context.Context, uploadURL string, file io.ReaderAt, start, length, size int64) error {
	for attempt := 1; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, io.NewSectionReader(file, start, length))
		if err != nil {
			return err
		}
		req.ContentLength = length
		req.Header.Set("Content-Type", "video/mp4")
		req.Header.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, start+length-1, size))
		res, err := t.HTTP.Do(req)
		if err == nil {
			res.Body.Close()
			switch {
			case res.StatusCode == http.StatusCreated || res.StatusCode == http.StatusPartialContent:
				return nil
			case res.StatusCode < 500:
				return fmt.Errorf("HTTP %d", res.StatusCode)
			}
			err = fmt.Errorf("HTTP %d", res.StatusCode)
		}
		if attempt == chunkAttempts {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt) * t.RetryWait):
		}
	}
}

func (t *TikTok) Status(ctx context.Context, accessToken, ref string) (platform.Status, error) {
	var out struct {
		Status string `json:"status"`
		Reason string `json:"fail_reason"`
	}
	err := t.api(ctx, http.MethodPost, "/v2/post/publish/status/fetch/", accessToken, map[string]string{"publish_id": ref}, &out)
	if err != nil {
		return platform.Status{}, err
	}
	switch out.Status {
	case "PUBLISH_COMPLETE":
		return platform.Status{State: platform.Published}, nil
	case "SEND_TO_USER_INBOX":
		return platform.Status{State: platform.Delivered}, nil
	case "FAILED":
		return platform.Status{State: platform.Failed, Reason: "TikTok: " + out.Reason}, nil
	}
	return platform.Status{State: platform.Pending}, nil
}
