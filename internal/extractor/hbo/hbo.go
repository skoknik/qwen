// Package hbo — экстрактор HBO hbo.com (1-to-1 аналог yt_dlp/extractor/hbo.py).
package hbo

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

func (e *Extractor) Name() string { return "hbo" }

func (e *Extractor) Domains() []string {
	return []string{"hbo.com", "www.hbo.com"}
}

var reHBOVideo = regexp.MustCompile(`/video/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHBOVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reHBOVideo.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID HBO из %s", u)
	}
	id := m[1]
	apiURL := "https://www.hbo.com/api/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("HBO API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type hboResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"summary"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"imageUrl"`
	Streams     struct {
		HLS  string `json:"hls"`
		DASH string `json:"dash"`
		MP4  string `json:"mp4"`
	} `json:"streams"`
}

// ParseVideoJSON разбирает JSON видео HBO.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp hboResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON HBO: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumbnail,
		Uploader:    "HBO",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "hbo",
	}
	if resp.Streams.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      resp.Streams.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if resp.Streams.DASH != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      resp.Streams.DASH,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  10900,
		})
	}
	if resp.Streams.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      resp.Streams.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки HBO %s не найдены", id)
	}
	return info, nil
}
