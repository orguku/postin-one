// Package youtube uploads videos with the YouTube Data API v3.
package youtube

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
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"postin.one/internal/platform"
)

const (
	scopeUpload = "https://www.googleapis.com/auth/youtube.upload"
	scopeRead   = "https://www.googleapis.com/auth/youtube.readonly" // the connected channel's name and picture

	maxTitle       = 100  // characters
	maxDescription = 5000 // bytes
	// "People & Blogs"; the API needs a category
	category = "22"

	apiTimeout    = 30 * time.Second
	uploadTimeout = time.Hour
)

type YouTube struct {
	ClientID, Secret string
	HTTP             *http.Client
	OAuth, API       string // overridden by tests
}

func New(clientID, secret string) *YouTube {
	return &YouTube{
		ClientID: clientID, Secret: secret,
		OAuth: "https://oauth2.googleapis.com", API: "https://www.googleapis.com",
		HTTP: &http.Client{Timeout: uploadTimeout},
	}
}

func (y *YouTube) Name() string { return "youtube" }

func (y *YouTube) AuthURL(state, redirectURI string) string {
	return "https://accounts.google.com/o/oauth2/v2/auth?" + url.Values{
		"client_id": {y.ClientID}, "redirect_uri": {redirectURI}, "state": {state}, "response_type": {"code"},
		"scope": {scopeUpload + " " + scopeRead},
		// offline and consent: a refresh token is needed to post later.
		// select_account: people with several Google accounts pick the right one.
		"access_type": {"offline"}, "prompt": {"select_account consent"},
	}.Encode()
}

type tokenResponse struct {
	Access    string `json:"access_token"`
	Refresh   string `json:"refresh_token"`
	ExpiresIn int    `json:"expires_in"`
	Scope     string `json:"scope"`
	Error     string `json:"error"`
	Subtype   string `json:"error_subtype"`
}

func (y *YouTube) form(ctx context.Context, path string, values url.Values) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, y.OAuth+path, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return y.HTTP.Do(req)
}

func (y *YouTube) token(ctx context.Context, values url.Values) (tokenResponse, platform.Token, error) {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	values.Set("client_id", y.ClientID)
	values.Set("client_secret", y.Secret)
	var out tokenResponse
	res, err := y.form(ctx, "/token", values)
	if err != nil {
		return out, platform.Token{}, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests {
		return out, platform.Token{}, fmt.Errorf("youtube: HTTP %d", res.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out); err != nil {
		return out, platform.Token{}, err
	}
	// invalid_grant on a refresh: the user revoked access, or the token expired
	// invalid_rapt is a Workspace session policy, not the end of the grant
	if out.Error == "invalid_grant" && out.Subtype != "invalid_rapt" && values.Get("grant_type") == "refresh_token" {
		return out, platform.Token{}, fmt.Errorf("%w: %w", platform.ErrRevoked,
			&platform.Rejected{Reason: "YouTube access ended, connect the channel again"})
	}
	if out.Access == "" {
		return out, platform.Token{}, &platform.Rejected{Reason: "Google refused the authorization, connect the channel again"}
	}
	return out, platform.Token{
		Access: out.Access, Refresh: out.Refresh,
		ExpiresAt: time.Now().Add(time.Duration(out.ExpiresIn) * time.Second),
	}, nil
}

// failure turns a Data API error answer into the platform's error kinds.
func failure(res *http.Response) error {
	var body struct {
		Error struct {
			Message string `json:"message"`
			Errors  []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body)
	reason := ""
	if len(body.Error.Errors) > 0 {
		reason = body.Error.Errors[0].Reason
	}
	switch {
	// 401: the access token may only need refreshing
	case res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests ||
		res.StatusCode == http.StatusUnauthorized || reason == "rateLimitExceeded":
		return fmt.Errorf("youtube: HTTP %d %s", res.StatusCode, reason)
	case reason == "quotaExceeded":
		return &platform.Rejected{Reason: "The daily YouTube upload limit of this service is used up. Post again tomorrow"}
	}
	return &platform.Rejected{Reason: fmt.Sprintf("YouTube: %s (%s)", body.Error.Message, reason)}
}

func (y *YouTube) channels(ctx context.Context, accessToken string) ([]platform.Account, error) {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, y.API+"/youtube/v3/channels?part=snippet&mine=true", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	res, err := y.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, failure(res)
	}
	var out struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Title      string `json:"title"`
				Thumbnails struct {
					Default struct {
						URL string `json:"url"`
					} `json:"default"`
				} `json:"thumbnails"`
			} `json:"snippet"`
		} `json:"items"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out); err != nil {
		return nil, err
	}
	var accounts []platform.Account
	for _, item := range out.Items {
		accounts = append(accounts, platform.Account{ID: item.ID, Name: item.Snippet.Title, Avatar: item.Snippet.Thumbnails.Default.URL})
	}
	if len(accounts) == 0 {
		return nil, &platform.Rejected{Reason: "This Google account has no YouTube channel"}
	}
	return accounts, nil
}

func (y *YouTube) Exchange(ctx context.Context, code, redirectURI string) ([]platform.Grant, error) {
	res, token, err := y.token(ctx, url.Values{
		"code": {code}, "grant_type": {"authorization_code"}, "redirect_uri": {redirectURI},
	})
	if err != nil {
		return nil, err
	}
	granted := strings.Fields(res.Scope)
	if !slices.Contains(granted, scopeUpload) || !slices.Contains(granted, scopeRead) || token.Refresh == "" {
		return nil, &platform.Rejected{Reason: "Allow every requested YouTube permission to connect the channel"}
	}
	accounts, err := y.channels(ctx, token.Access)
	if err != nil {
		return nil, err
	}
	// an upload cannot name a channel, so a grant must mean exactly one
	if len(accounts) != 1 {
		return nil, &platform.Rejected{Reason: "Choose a single YouTube channel when you connect"}
	}
	return []platform.Grant{{Token: token, Account: accounts[0]}}, nil
}

func (y *YouTube) Refresh(ctx context.Context, refreshToken string) (platform.Token, error) {
	_, token, err := y.token(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshToken}})
	return token, err
}

// Revoke ends the grant of this Google account, as YouTube's policy asks when a
// channel is disconnected.
func (y *YouTube) Revoke(ctx context.Context, accessToken string) error {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	res, err := y.form(ctx, "/revoke", url.Values{"token": {accessToken}})
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("youtube: revoke answered HTTP %d", res.StatusCode)
	}
	return nil
}

func (y *YouTube) Account(ctx context.Context, accessToken string) (platform.Account, error) {
	accounts, err := y.channels(ctx, accessToken)
	if err != nil {
		return platform.Account{}, err
	}
	return accounts[0], nil
}

func (y *YouTube) Options(ctx context.Context, accessToken string) (json.RawMessage, error) {
	account, err := y.Account(ctx, accessToken)
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]string{"name": account.Name, "id": account.ID})
}

// Settings are the choices on the upload form. Visibility and the audience
// declaration have no default.
type Settings struct {
	Title       string `json:"title"`
	Privacy     string `json:"privacy"`
	MadeForKids string `json:"made_for_kids"` // "yes" or "no"
	AIGenerated bool   `json:"ai_generated"`
	Consent     bool   `json:"consent"`
}

func parse(raw json.RawMessage) (Settings, error) {
	var s Settings
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&s); err != nil {
		return s, &platform.Rejected{Reason: "The YouTube settings are not valid"}
	}
	return s, nil
}

func check(s Settings, caption string) error {
	reject := func(reason string) error { return &platform.Rejected{Reason: reason} }
	switch {
	case !s.Consent:
		return reject("Confirm the YouTube upload statement before posting")
	case strings.TrimSpace(s.Title) == "":
		return reject("Enter a title for YouTube")
	case utf8.RuneCountInString(s.Title) > maxTitle:
		return reject(fmt.Sprintf("The YouTube title is longer than %d characters", maxTitle))
	case len(caption) > maxDescription:
		return reject(fmt.Sprintf("The YouTube description is longer than %d bytes", maxDescription))
	case strings.ContainsAny(s.Title+caption, "<>"):
		return reject("YouTube does not allow < or > in the title or description")
	case s.Privacy != "public" && s.Privacy != "unlisted" && s.Privacy != "private":
		return reject("Choose who can see this video on YouTube")
	case s.MadeForKids != "yes" && s.MadeForKids != "no":
		return reject("Say whether this video is made for kids")
	}
	return nil
}

func (y *YouTube) Validate(ctx context.Context, accessToken string, post platform.Post) error {
	s, err := parse(post.Settings)
	if err != nil {
		return err
	}
	if err := check(s, post.Caption); err != nil {
		return err
	}
	_, err = y.Account(ctx, accessToken)
	return err
}

// Start opens a resumable session. No video exists until the last byte arrives.
// The reference keeps the session address, which Status asks about.
func (y *YouTube) Start(ctx context.Context, accessToken string, post platform.Post) (string, string, error) {
	s, err := parse(post.Settings)
	if err != nil {
		return "", "", err
	}
	body, err := json.Marshal(map[string]any{
		"snippet": map[string]any{"title": s.Title, "description": post.Caption, "categoryId": category},
		"status": map[string]any{
			"privacyStatus": s.Privacy, "selfDeclaredMadeForKids": s.MadeForKids == "yes",
			"containsSyntheticMedia": s.AIGenerated,
		},
	})
	if err != nil {
		return "", "", err
	}
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		y.API+"/upload/youtube/v3/videos?uploadType=resumable&part=snippet,status", bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	req.Header.Set("X-Upload-Content-Type", "video/mp4")
	req.Header.Set("X-Upload-Content-Length", strconv.FormatInt(post.Media.Size, 10))
	res, err := y.HTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", "", failure(res)
	}
	session := res.Header.Get("Location")
	if !y.ours(session) {
		return "", "", errors.New("youtube: no usable upload session")
	}
	return strconv.FormatInt(post.Media.Size, 10) + " " + session, session, nil
}

// ours keeps the token from being sent anywhere but the API host.
func (y *YouTube) ours(session string) bool { return strings.HasPrefix(session, y.API+"/") }

// Upload sends the file in one request.
// ponytail: no resuming; an interrupted upload ends as "check the platform".
// Resume from the Range of a 308 answer if that happens often.
func (y *YouTube) Upload(ctx context.Context, accessToken, session string, post platform.Post) error {
	if !y.ours(session) {
		return errors.New("youtube: unusable upload session")
	}
	file, err := post.Media.Open()
	if err != nil {
		return err
	}
	defer file.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, session, io.NewSectionReader(file, 0, post.Media.Size))
	if err != nil {
		return err
	}
	req.ContentLength = post.Media.Size
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "video/mp4")
	res, err := y.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated {
		return fmt.Errorf("youtube: upload answered HTTP %d", res.StatusCode)
	}
	return nil
}

// Status asks the session what it has. A finished session answers again with
// the video it created.
func (y *YouTube) Status(ctx context.Context, accessToken, ref string) (platform.Status, error) {
	size, session, ok := strings.Cut(ref, " ")
	if !ok || !y.ours(session) {
		return platform.Status{}, errors.New("youtube: unusable reference")
	}
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, session, http.NoBody)
	if err != nil {
		return platform.Status{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Range", "bytes */"+size)
	res, err := y.HTTP.Do(req)
	if err != nil {
		return platform.Status{}, err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusOK || res.StatusCode == http.StatusCreated:
		var video struct {
			Status struct {
				Upload string `json:"uploadStatus"`
			} `json:"status"`
		}
		if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&video); err != nil {
			return platform.Status{}, err
		}
		switch video.Status.Upload {
		case "uploaded", "processed":
			return platform.Status{State: platform.Published}, nil
		case "failed", "rejected", "deleted":
			return platform.Status{State: platform.Failed, Reason: "YouTube did not keep the video (" + video.Status.Upload + ")"}, nil
		}
		return platform.Status{State: platform.Pending}, nil
	case res.StatusCode >= 500 || res.StatusCode == http.StatusUnauthorized:
		return platform.Status{}, fmt.Errorf("youtube: HTTP %d", res.StatusCode)
	}
	// 308: incomplete. 404: the session expired. Neither proves a result, so
	// the worker gives up in time and asks the user to check the channel.
	return platform.Status{State: platform.Pending}, nil
}
