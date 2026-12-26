// Package bluesky — экстрактор Bluesky (1-to-1 аналог yt_dlp/extractor/bluesky.py).
package bluesky

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "bluesky" }

func (e *Extractor) Domains() []string {
	return []string{"bsky.app"}
}

var rePostPath = regexp.MustCompile(`^/profile/([^/]+)/post/([A-Za-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePostPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePostPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("некорректный URL Bluesky: %s", u)
	}
	handle, rkey := m[1], m[2]
	atURI := fmt.Sprintf("at://%s/app.bsky.feed.post/%s", handle, rkey)
	apiURL := "https://public.api.bsky.app/xrpc/app.bsky.feed.getPostThread?depth=0&uri=" + url.QueryEscape(atURI)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Bluesky public API: %w", err)
	}
	return ParsePostThread(raw, rkey, u.String())
}

type bskyThread struct {
	Thread struct {
		Post struct {
			Author struct {
				Handle      string `json:"handle"`
				DisplayName string `json:"displayName"`
			} `json:"author"`
			Record struct {
				Text string `json:"text"`
			} `json:"record"`
			Embed struct {
				Playlist  string `json:"playlist"`
				Thumbnail string `json:"thumbnail"`
				Aspect    struct {
					Width  int `json:"width"`
					Height int `json:"height"`
				} `json:"aspectRatio"`
			} `json:"embed"`
			LikeCount int64 `json:"likeCount"`
		} `json:"post"`
	} `json:"thread"`
}

// ParsePostThread разбирает ответ public.api.bsky.app/xrpc/app.bsky.feed.getPostThread.
func ParsePostThread(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var bt bskyThread
	if err := json.Unmarshal(data, &bt); err != nil {
		return nil, fmt.Errorf("разбор JSON Bluesky: %w", err)
	}
	post := bt.Thread.Post
	if post.Embed.Playlist == "" {
		return nil, fmt.Errorf("видео в посте Bluesky %s не найдено", id)
	}
	title := post.Record.Text
	if title == "" {
		title = "Bluesky " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   post.Author.DisplayName,
		UploaderID: post.Author.Handle,
		LikeCount:  post.LikeCount,
		Thumbnail:  post.Embed.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "bluesky",
		Formats: []model.Format{{
			ID:          "hls",
			URL:         post.Embed.Playlist,
			ManifestURL: post.Embed.Playlist,
			Ext:         "mp4",
			Protocol:    "m3u8",
			Width:       post.Embed.Aspect.Width,
			Height:      post.Embed.Aspect.Height,
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10720,
			Label:       "HLS",
		}},
	}, nil
}
