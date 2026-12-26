// Package tubitv — экстрактор Tubi TV tubitv.com (1-to-1 аналог yt_dlp/extractor/tubitv.py).
package tubitv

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

func (e *Extractor) Name() string { return "tubitv" }

func (e *Extractor) Domains() []string {
	return []string{"tubitv.com", "www.tubitv.com"}
}

var reTubiID = regexp.MustCompile(`/(?:movies|tv-shows|video)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTubiID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTubiID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TubiTV из %s", u)
	}
	id := m[1]
	apiURL := "https://tubitv.com/oz/videos/" + id + "/content"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TubiTV API: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type tubiContent struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Duration    int      `json:"duration"`
	Thumbnails  []string `json:"thumbnails"`
	VideoURL    string   `json:"url"`
	Resources   []struct {
		Manifest struct {
			URL string `json:"url"`
		} `json:"manifest"`
		Type string `json:"type"`
	} `json:"video_resources"`
}

// ParseContentJSON разбирает JSON tubitv.com/oz/videos/<id>/content.
func ParseContentJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var c tubiContent
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("разбор JSON TubiTV: %w", err)
	}
	thumb := ""
	if len(c.Thumbnails) > 0 {
		thumb = c.Thumbnails[0]
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       c.Title,
		Description: c.Description,
		Duration:    float64(c.Duration),
		Thumbnail:   thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tubitv",
	}
	for i, r := range c.Resources {
		if r.Manifest.URL == "" {
			continue
		}
		proto := "m3u8"
		if strings.Contains(r.Manifest.URL, ".mpd") || strings.Contains(strings.ToLower(r.Type), "dash") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("tubi-%d", i),
			URL:      r.Manifest.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 && c.VideoURL != "" {
		proto := "https"
		if strings.Contains(c.VideoURL, ".m3u8") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "tubi-main",
			URL:      c.VideoURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TubiTV %s не найдены", id)
	}
	return info, nil
}
