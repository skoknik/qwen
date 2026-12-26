// Package abc — экстрактор ABC / ABC iView (1-to-1 аналог yt_dlp/extractor/abc.py).
package abc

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

func (e *Extractor) Name() string { return "abc" }

func (e *Extractor) Domains() []string {
	return []string{"abc.net.au", "iview.abc.net.au"}
}

var (
	reIviewID = regexp.MustCompile(`/(?:video|show/[^/]+/series/\d+/video)/([A-Z]{2}\d{6,}[A-Z]\d+)`)
	reNewsID  = regexp.MustCompile(`/news/\d{4}-\d{2}-\d{2}/[^/]+/(\d+)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIviewID.MatchString(u.Path) || reNewsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	if m := reIviewID.FindStringSubmatch(u.Path); m != nil {
		id := m[1]
		apiURL := "https://iview.abc.net.au/api/programs/" + id
		raw, err := opts.Client.GetContext(ctx, apiURL, nil)
		if err != nil {
			return nil, fmt.Errorf("ABC iView API: %w", err)
		}
		return ParseIviewProgram(raw, id, u.String())
	}
	if m := reNewsID.FindStringSubmatch(u.Path); m != nil {
		id := m[1]
		page, err := opts.Client.GetContext(ctx, u.String(), nil)
		if err != nil {
			return nil, fmt.Errorf("ABC News page: %w", err)
		}
		return ParseNewsHTML(page, id, u.String())
	}
	return nil, fmt.Errorf("не удалось распознать URL ABC: %s", u)
}

type iviewProgram struct {
	EpisodeHouseNumber string `json:"episodeHouseNumber"`
	Title              string `json:"title"`
	Description        string `json:"description"`
	Thumbnail          string `json:"thumbnail"`
	Duration           int    `json:"duration"`
	Playlist           []struct {
		Type    string            `json:"type"`
		Streams map[string]any    `json:"streams"`
	} `json:"playlist"`
}

// ParseIviewProgram разбирает JSON-ответ iview.abc.net.au/api/programs/<id>.
func ParseIviewProgram(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var p iviewProgram
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON ABC iView: %w", err)
	}
	id := p.EpisodeHouseNumber
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Description,
		Thumbnail:   p.Thumbnail,
		Duration:    float64(p.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "abc",
	}
	for _, pl := range p.Playlist {
		if hls, ok := pl.Streams["hls"].(map[string]any); ok {
			for k, v := range hls {
				if link, ok := v.(string); ok && link != "" {
					h := 720
					if strings.Contains(k, "1080") {
						h = 1080
					}
					info.Formats = append(info.Formats, model.Format{
						ID:       "hls-" + k,
						URL:      link,
						Ext:      "mp4",
						Protocol: "m3u8",
						Height:   h,
						HasVideo: true,
						HasAudio: true,
						Quality:  10000 + h,
					})
				}
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ABC iView %s не найдены", id)
	}
	return info, nil
}

var reABCM3U8 = regexp.MustCompile(`https?://[^"'\s]+\.m3u8[^"'\s]*`)

// ParseNewsHTML извлекает HLS-потоки со страницы новости abc.net.au.
func ParseNewsHTML(page []byte, id, pageURL string) (*model.VideoInfo, error) {
	m := reABCM3U8.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("HLS-поток ABC News %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      "ABC News " + id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "abc",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      string(m[0]),
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
