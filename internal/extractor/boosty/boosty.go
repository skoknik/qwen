// Package boosty — экстрактор Boosty boosty.to (1-to-1 аналог yt_dlp/extractor/boosty.py).
package boosty

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "boosty" }

func (e *Extractor) Domains() []string {
	return []string{"boosty.to"}
}

var reBoostyPost = regexp.MustCompile(`^/([^/]+)/posts/([a-f0-9-]{8,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBoostyPost.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBoostyPost.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь блог/пост Boosty из %s", u)
	}
	blog, postID := m[1], m[2]
	apiURL := fmt.Sprintf("https://api.boosty.to/v1/blog/%s/post/%s", url.PathEscape(blog), url.PathEscape(postID))
	raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{"Referer": "https://boosty.to/"})
	if err != nil {
		return nil, fmt.Errorf("API Boosty: %w", err)
	}
	return ParsePostJSON(raw, postID, u.String())
}

type boostyPost struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	User  struct {
		Name string `json:"name"`
	} `json:"user"`
	Data []struct {
		Type       string `json:"type"`
		Title      string `json:"title"`
		Duration   int    `json:"duration"`
		Preview    string `json:"preview"`
		PlayerURLs []struct {
			Type string `json:"type"`
			URL  string `json:"url"`
		} `json:"playerUrls"`
	} `json:"data"`
}

var boostyHeights = map[string]int{
	"ultra_hd": 2160,
	"quad_hd":  1440,
	"full_hd":  1080,
	"high":     720,
	"medium":   480,
	"low":      360,
	"lowest":   240,
	"tiny":     144,
}

// ParsePostJSON разбирает JSON-ответ api.boosty.to/v1/blog/<blog>/post/<id>.
func ParsePostJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var p boostyPost
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Boosty: %w", err)
	}
	id := p.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      p.Title,
		Uploader:   p.User.Name,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "boosty",
	}
	for _, block := range p.Data {
		if block.Type != "ok_video" && len(block.PlayerURLs) == 0 {
			continue
		}
		if info.Duration == 0 && block.Duration > 0 {
			info.Duration = block.Duration
		}
		if info.Thumbnail == "" && block.Preview != "" {
			info.Thumbnail = block.Preview
		}
		if info.Title == "" && block.Title != "" {
			info.Title = block.Title
		}
		for _, pu := range block.PlayerURLs {
			if pu.URL == "" {
				continue
			}
			proto := "https"
			if strings.Contains(pu.Type, "hls") || strings.Contains(pu.URL, ".m3u8") {
				proto = "m3u8"
			} else if strings.Contains(pu.Type, "dash") || strings.Contains(pu.URL, ".mpd") {
				proto = "dash"
			}
			h := boostyHeights[pu.Type]
			info.Formats = append(info.Formats, model.Format{
				ID:       pu.Type,
				URL:      pu.URL,
				Ext:      "mp4",
				Protocol: proto,
				Height:   h,
				HasVideo: true,
				HasAudio: true,
				Quality:  10000 + h,
				Label:    pu.Type,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео-потоки Boosty в посте %s не найдены", id)
	}
	return info, nil
}
