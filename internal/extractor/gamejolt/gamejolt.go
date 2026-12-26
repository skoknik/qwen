// Package gamejolt — экстрактор Game Jolt (игровое комьюнити) gamejolt.com (1-to-1 аналог yt_dlp/extractor/gamejolt.py).
package gamejolt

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

func (e *Extractor) Name() string { return "gamejolt" }

func (e *Extractor) Domains() []string {
	return []string{"gamejolt.com", "www.gamejolt.com"}
}

var reGJPath = regexp.MustCompile(`/p/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGJPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "gamejolt"
	if m := reGJPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://gamejolt.com/site-api/web/posts/view/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("GameJolt: %w", err)
	}
	return ParsePostJSON(raw, id, u.String())
}

type gjResp struct {
	Payload struct {
		Post struct {
			LeadStr string `json:"leadStr"`
			User    struct {
				DisplayName string `json:"display_name"`
			} `json:"user"`
			Videos []struct {
				PosterURL string `json:"poster_url"`
				Manifests []struct {
					URL  string `json:"url"`
					Type string `json:"type"`
				} `json:"manifests"`
			} `json:"videos"`
		} `json:"post"`
	} `json:"payload"`
}

// ParsePostJSON разбирает JSON-ответ поста Game Jolt.
func ParsePostJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r gjResp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON GameJolt: %w", err)
	}
	var formats []model.Format
	thumb := ""
	for _, vid := range r.Payload.Post.Videos {
		if thumb == "" {
			thumb = vid.PosterURL
		}
		for i, m := range vid.Manifests {
			if m.URL == "" {
				continue
			}
			ext := "m3u8"
			proto := "m3u8_native"
			if m.Type == "dash" {
				ext = "mpd"
				proto = "http_dash_segments"
			}
			formats = append(formats, model.Format{
				ID:       fmt.Sprintf("gj-%d", i),
				URL:      m.URL,
				Ext:      ext,
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  11080 - i*100,
			})
		}
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("видеопотоки GameJolt %s не найдены", id)
	}
	title := r.Payload.Post.LeadStr
	if title == "" {
		title = "GameJolt " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   r.Payload.Post.User.DisplayName,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "gamejolt",
		Formats:    formats,
	}, nil
}
