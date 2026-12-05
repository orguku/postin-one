// Package facebook publishes videos to Facebook Pages with the Graph API.
package facebook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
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
	version = "v27.0"
	// business_management is not requested: only Pages the person manages
	// directly are listed.
	scopes = "pages_show_list,pages_read_engagement,pages_manage_posts"

	// our own limits; the documentation read does not state Meta's
	maxCaption = 5000
	maxTitle   = 255

	apiTimeout    = 30 * time.Second
	uploadTimeout = 10 * time.Minute
	attempts      = 3
	maxPages      = 10 // pages of 100 results each
)

type Facebook struct {
	AppID, Secret string
	HTTP          *http.Client
	Graph         string // overridden by tests
	RetryWait     time.Duration
}

func New(appID, secret string) *Facebook {
	return &Facebook{
		AppID: appID, Secret: secret, RetryWait: 2 * time.Second,
		// Meta deprecated graph-video.facebook.com for uploads (Video API overview, read 5/12/2026)
		Graph: "https://graph.facebook.com/" + version,
		HTTP:  &http.Client{Timeout: uploadTimeout},
	}
}

func (f *Facebook) Name() string { return "facebook" }

func (f *Facebook) AuthURL(state, redirectURI string) string {
	return "https://www.facebook.com/" + version + "/dialog/oauth?" + url.Values{
		"client_id": {f.AppID}, "redirect_uri": {redirectURI}, "state": {state},
		"response_type": {"code"}, "scope": {scopes},
	}.Encode()
}

// transient lists the error codes Meta documents as worth retrying.
var transient = []int{1, 2, 4, 17, 341, 368, 6001}

const (
	invalidToken    = 190
	appDeauthorized = 458
)

type graphError struct {
	Message   string `json:"message"`
	UserMsg   string `json:"error_user_msg"`
	Code      int    `json:"code"`
	Subcode   int    `json:"error_subcode"`
	Transient bool   `json:"is_transient"`
}

// do sends a request and turns Graph errors into the platform's error kinds.
func (f *Facebook) do(req *http.Request, accessToken string, out any) error {
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}
	res, err := f.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return err
	}
	var failure struct {
		Error *graphError `json:"error"`
	}
	decodeErr := json.Unmarshal(body, &failure)
	e := failure.Error
	switch {
	case res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests ||
		e != nil && (e.Transient || slices.Contains(transient, e.Code)):
		return fmt.Errorf("facebook: HTTP %d", res.StatusCode)
	case e != nil:
		message := e.UserMsg
		if message == "" {
			message = e.Message
		}
		rejected := &platform.Rejected{Reason: fmt.Sprintf("Facebook: %s (%d)", message, e.Code)}
		if e.Code == invalidToken && e.Subcode == appDeauthorized {
			return fmt.Errorf("%w: %w", platform.ErrRevoked, rejected)
		}
		return rejected
	case res.StatusCode != http.StatusOK || decodeErr != nil:
		return fmt.Errorf("facebook: unreadable answer, HTTP %d", res.StatusCode)
	case out == nil:
		return nil
	}
	return json.Unmarshal(body, out)
}

func (f *Facebook) get(ctx context.Context, address, accessToken string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	return f.do(req, accessToken, out)
}

func (f *Facebook) post(ctx context.Context, address, accessToken string, form url.Values, out any) error {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return f.do(req, accessToken, out)
}

type userToken struct {
	Access string `json:"access_token"`
}

type page struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Token   string   `json:"access_token"`
	Tasks   []string `json:"tasks"`
	Picture struct {
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
	} `json:"picture"`
}

func (p page) account() platform.Account {
	return platform.Account{ID: p.ID, Name: p.Name, Avatar: p.Picture.Data.URL}
}

// Exchange returns one grant for every Page the person shared and may post to.
func (f *Facebook) Exchange(ctx context.Context, code, redirectURI string) ([]platform.Grant, error) {
	var short, long userToken
	err := f.get(ctx, f.Graph+"/oauth/access_token?"+url.Values{
		"client_id": {f.AppID}, "client_secret": {f.Secret}, "redirect_uri": {redirectURI}, "code": {code},
	}.Encode(), "", &short)
	if err != nil {
		return nil, err
	}
	// Page tokens taken with a long-lived user token do not expire on a timer.
	// The user token itself is not kept.
	err = f.get(ctx, f.Graph+"/oauth/access_token?"+url.Values{
		"grant_type": {"fb_exchange_token"}, "client_id": {f.AppID}, "client_secret": {f.Secret}, "fb_exchange_token": {short.Access},
	}.Encode(), "", &long)
	if err != nil {
		return nil, err
	}
	var permissions struct {
		Data []struct{ Permission, Status string } `json:"data"`
	}
	if err := f.get(ctx, f.Graph+"/me/permissions", long.Access, &permissions); err != nil {
		return nil, err
	}
	for _, scope := range strings.Split(scopes, ",") {
		if !slices.ContainsFunc(permissions.Data, func(p struct{ Permission, Status string }) bool {
			return p.Permission == scope && p.Status == "granted"
		}) {
			return nil, &platform.Rejected{Reason: "Allow every requested Facebook permission to connect your Pages"}
		}
	}

	var grants []platform.Grant
	next := f.Graph + "/me/accounts?fields=id,name,access_token,tasks,picture{url}&limit=100"
	for range maxPages {
		var list struct {
			Data   []page `json:"data"`
			Paging struct {
				Next string `json:"next"`
			} `json:"paging"`
		}
		if err := f.get(ctx, next, long.Access, &list); err != nil {
			return nil, err
		}
		for _, p := range list.Data {
			if p.Token != "" && slices.Contains(p.Tasks, "CREATE_CONTENT") {
				grants = append(grants, platform.Grant{
					Account: p.account(),
					Token:   platform.Token{Access: p.Token, ExpiresAt: time.Now().AddDate(50, 0, 0)},
				})
			}
		}
		// the token goes only to Meta, wherever the answer points
		if !strings.HasPrefix(list.Paging.Next, f.Graph[:strings.LastIndex(f.Graph, "/")+1]) {
			break
		}
		next = list.Paging.Next
	}
	if len(grants) == 0 {
		return nil, &platform.Rejected{Reason: "No Facebook Page you can create content on was shared"}
	}
	return grants, nil
}

func (f *Facebook) Refresh(context.Context, string) (platform.Token, error) {
	return platform.Token{}, &platform.Rejected{Reason: "Connect the Facebook Page again"}
}

// Revoke: Facebook withdraws an app for a whole person, which would also cut
// their other Pages, so there is nothing safe to call for one Page.
func (f *Facebook) Revoke(context.Context, string) error {
	return errors.New("facebook: access is removed in the person's Facebook settings")
}

func (f *Facebook) Account(ctx context.Context, accessToken string) (platform.Account, error) {
	var p page
	err := f.get(ctx, f.Graph+"/me?fields=id,name,picture{url}", accessToken, &p)
	return p.account(), err
}

func (f *Facebook) Options(ctx context.Context, accessToken string) (json.RawMessage, error) {
	account, err := f.Account(ctx, accessToken)
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]string{"name": account.Name})
}

type Settings struct {
	Title string `json:"title"`
	// Draft keeps the video unpublished on the Page, for its admins to post later.
	Draft bool `json:"draft"`
}

// a draft is marked in the reference, so the status knows what "done" means
const draftMark = " draft"

func parse(raw json.RawMessage) (Settings, error) {
	var s Settings
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&s); err != nil {
		return s, &platform.Rejected{Reason: "The Facebook settings are not valid"}
	}
	return s, nil
}

func check(s Settings, post platform.Post) error {
	switch {
	case utf8.RuneCountInString(s.Title) > maxTitle:
		return &platform.Rejected{Reason: fmt.Sprintf("The title is longer than %d characters", maxTitle)}
	case utf8.RuneCountInString(post.Caption) > maxCaption:
		return &platform.Rejected{Reason: fmt.Sprintf("The text is longer than %d characters", maxCaption)}
	}
	return nil
}

func (f *Facebook) Validate(ctx context.Context, accessToken string, post platform.Post) error {
	s, err := parse(post.Settings)
	if err != nil {
		return err
	}
	if err := check(s, post); err != nil {
		return err
	}
	_, err = f.Account(ctx, accessToken)
	return err
}

// videos is the Page's own video edge: with a Page token, "me" is the Page.
func (f *Facebook) videos() string { return f.Graph + "/me/videos" }

type offsets struct {
	Start string `json:"start_offset"`
	End   string `json:"end_offset"`
}

func (o offsets) bytes(size int64) (int64, int64, error) {
	start, err1 := strconv.ParseInt(o.Start, 10, 64)
	end, err2 := strconv.ParseInt(o.End, 10, 64)
	if err1 != nil || err2 != nil || start < 0 || end < start || end > size {
		return 0, 0, errors.New("facebook: unusable upload offsets")
	}
	return start, end, nil
}

// Start opens a chunked upload. It returns the video id before any content is
// sent; nothing is published until the finish call.
func (f *Facebook) Start(ctx context.Context, accessToken string, post platform.Post) (string, string, error) {
	s, err := parse(post.Settings)
	if err != nil {
		return "", "", err
	}
	var out struct {
		offsets
		Session string `json:"upload_session_id"`
		Video   string `json:"video_id"`
	}
	err = f.post(ctx, f.videos(), accessToken, url.Values{
		"upload_phase": {"start"}, "file_size": {strconv.FormatInt(post.Media.Size, 10)},
	}, &out)
	if err != nil {
		return "", "", err
	}
	if out.Session == "" || out.Video == "" {
		return "", "", errors.New("facebook: start returned no session")
	}
	ref := out.Video
	if s.Draft {
		ref += draftMark
	}
	return ref, out.Session + " " + out.Start + " " + out.End, nil
}

func (f *Facebook) transfer(ctx context.Context, accessToken, session string, file io.ReaderAt, start, end int64) (offsets, error) {
	var head bytes.Buffer
	form := multipart.NewWriter(&head)
	for name, value := range map[string]string{
		"upload_phase": "transfer", "upload_session_id": session, "start_offset": strconv.FormatInt(start, 10),
	} {
		if err := form.WriteField(name, value); err != nil {
			return offsets{}, err
		}
	}
	if _, err := form.CreateFormFile("video_file_chunk", "chunk"); err != nil {
		return offsets{}, err
	}
	tail := "\r\n--" + form.Boundary() + "--\r\n"
	// the chunk is streamed from the file, not held in memory
	body := io.MultiReader(bytes.NewReader(head.Bytes()), io.NewSectionReader(file, start, end-start), strings.NewReader(tail))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.videos(), body)
	if err != nil {
		return offsets{}, err
	}
	req.ContentLength = int64(head.Len()+len(tail)) + end - start
	req.Header.Set("Content-Type", form.FormDataContentType())
	var next offsets
	return next, f.do(req, accessToken, &next)
}

func (f *Facebook) Upload(ctx context.Context, accessToken, uploadURL string, post platform.Post) error {
	s, err := parse(post.Settings)
	if err != nil {
		return err
	}
	parts := strings.Fields(uploadURL)
	if len(parts) != 3 {
		return errors.New("facebook: unusable upload session")
	}
	session := parts[0]
	file, err := post.Media.Open()
	if err != nil {
		return err
	}
	defer file.Close()
	start, end, err := (offsets{parts[1], parts[2]}).bytes(post.Media.Size)
	if err != nil {
		return err
	}
	for start < end {
		var next offsets
		for attempt := 1; ; attempt++ {
			next, err = f.transfer(ctx, accessToken, session, file, start, end)
			var rejected *platform.Rejected
			if err == nil || errors.As(err, &rejected) || attempt == attempts {
				break
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * f.RetryWait):
			}
		}
		if err != nil {
			return err
		}
		nextStart, nextEnd, err := next.bytes(post.Media.Size)
		if err != nil {
			return err
		}
		if nextStart <= start {
			return errors.New("facebook: the upload is not advancing")
		}
		start, end = nextStart, nextEnd
	}
	if start != post.Media.Size {
		return errors.New("facebook: the upload ended before the whole file was sent")
	}
	// This publishes. It is sent once: if the answer is lost, the status tells.
	form := url.Values{"upload_phase": {"finish"}, "upload_session_id": {session}, "description": {post.Caption}}
	if s.Title != "" {
		form.Set("title", s.Title)
	}
	if s.Draft {
		form.Set("published", "false")
	}
	return f.post(ctx, f.videos(), accessToken, form, nil)
}

func (f *Facebook) Status(ctx context.Context, accessToken, ref string) (platform.Status, error) {
	var out struct {
		Status struct {
			Video      string `json:"video_status"`
			Publishing struct {
				Status  string `json:"status"`
				Publish string `json:"publish_status"`
			} `json:"publishing_phase"`
		} `json:"status"`
	}
	id, draft := strings.CutSuffix(ref, draftMark)
	if err := f.get(ctx, f.Graph+"/"+url.PathEscape(id)+"?fields=status", accessToken, &out); err != nil {
		return platform.Status{}, err
	}
	phase := out.Status.Publishing
	switch {
	case out.Status.Video == "error" || phase.Status == "error" || phase.Publish == "error":
		return platform.Status{State: platform.Failed, Reason: "Facebook could not process or publish the video"}, nil
	// a draft is done once Facebook has processed it; an admin posts it later
	case draft && out.Status.Video == "ready":
		return platform.Status{State: platform.Delivered}, nil
	// Published needs positive evidence. Meta's guides show both spellings.
	case out.Status.Video == "ready" && phase.Publish != "draft" && phase.Publish != "scheduled" &&
		(phase.Status == "complete" || phase.Status == "completed" || phase.Publish == "published"):
		return platform.Status{State: platform.Published}, nil
	}
	return platform.Status{State: platform.Pending}, nil
}
