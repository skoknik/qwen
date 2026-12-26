// Package sportbox — экстрактор Sportbox.ru (1-to-1 аналог yt_dlp/extractor/sportbox.py).
package sportbox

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

func (e *Extractor) Name() string { return "sportbox" }

func (e *Extractor) Domains() []string {
	return []string{"news.sportbox.ru", "sportbox.ru", "www.sportbox.ru"}
}

var reSBXID = regexp.MustCompile(`(?:nid_|media_id=)(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSBXID.MatchString(u.Path) || reSBXID.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSBXID.FindStringSubmatch(u.Path + "?" + u.RawQuery)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Sportbox из %s", u)
	}
	id := m[1]
	apiURL := "https://news.sportbox.ru/vdl/player/media/" + id + "?json=1"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Sportbox API: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type sbxResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseMediaJSON разбирает JSON плеера Sportbox.ru.
func ParseMediaJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp sbxResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Sportbox: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Poster,
		Uploader:    "Sportbox",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "sportbox",
	}
	if resp.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      resp.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if resp.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      resp.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Sportbox %s не найдены", id)
	}
	return info, nil
}
