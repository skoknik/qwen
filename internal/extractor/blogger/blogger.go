// Package blogger — экстрактор Google Blogger Video blogger.com (1-to-1 аналог yt_dlp/extractor/blogger.py).
package blogger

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

func (e *Extractor) Name() string { return "blogger" }

func (e *Extractor) Domains() []string {
	return []string{"blogger.com", "www.blogger.com"}
}

var reBloggerConfig = regexp.MustCompile(`(?s)VIDEO_CONFIG\s*=\s*(\{.*?\});`)

func (e *Extractor) Accept(u *url.URL) bool {
	return u.Path == "/video.g" && u.Query().Get("token") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Blogger HTML: %w", err)
	}
	m := reBloggerConfig.FindSubmatch(raw)
	if m == nil {
		return nil, fmt.Errorf("VIDEO_CONFIG Blogger не найден на %s", u)
	}
	return ParseVideoConfigJSON(m[1], u.Query().Get("token"), u.String())
}

type bloggerConfig struct {
	ContentID string `json:"iframe_id"`
	Thumbnail string `json:"thumbnail"`
	Streams   []struct {
		PlayURL  string `json:"play_url"`
		FormatID int    `json:"format_id"`
	} `json:"streams"`
}

// ParseVideoConfigJSON разбирает JSON VIDEO_CONFIG Blogger.
func ParseVideoConfigJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var cfg bloggerConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON Blogger: %w", err)
	}
	id := cfg.ContentID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      "Blogger Video " + id,
		Thumbnail:  cfg.Thumbnail,
		Uploader:   "Blogger",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "blogger",
	}
	for i, s := range cfg.Streams {
		if s.PlayURL == "" {
			continue
		}
		fid := fmt.Sprintf("fmt-%d", s.FormatID)
		if s.FormatID == 0 {
			fid = fmt.Sprintf("s-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: s.PlayURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Blogger %s не найдены", id)
	}
	return info, nil
}
