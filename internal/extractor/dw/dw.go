// Package dw — экстрактор Deutsche Welle dw.com (1-to-1 аналог yt_dlp/extractor/dw.py).
package dw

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

func (e *Extractor) Name() string { return "dw" }

func (e *Extractor) Domains() []string {
	return []string{"dw.com", "www.dw.com"}
}

var reDWID = regexp.MustCompile(`/(?:av|video|a)-(\d{7,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDWID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDWID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID DW из %s", u)
	}
	id := m[1]
	apiURL := "https://www.dw.com/graph-api/en/content/video/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("DW API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type dwResp struct {
	Data struct {
		Content struct {
			ID          json.Number `json:"id"`
			Title       string      `json:"title"`
			Teaser      string      `json:"teaser"`
			Duration    float64     `json:"duration"`
			PosterURL   string      `json:"posterImageUrl"`
			HLSStream   string      `json:"hlsVideoSrc"`
			MP4Sources  []struct {
				URL     string `json:"url"`
				Quality string `json:"quality"`
			} `json:"mp4Sources"`
		} `json:"content"`
	} `json:"data"`
}

// ParseVideoJSON разбирает GraphQL JSON видео Deutsche Welle.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp dwResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON DW: %w", err)
	}
	c := resp.Data.Content
	id := c.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       c.Title,
		Description: c.Teaser,
		Duration:    c.Duration,
		Thumbnail:   c.PosterURL,
		Uploader:    "Deutsche Welle",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dw",
	}
	if c.HLSStream != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      c.HLSStream,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, mp4 := range c.MP4Sources {
		if mp4.URL == "" {
			continue
		}
		fid := mp4.Quality
		if fid == "" {
			fid = fmt.Sprintf("mp4-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			Label:    mp4.Quality,
			URL:      mp4.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки DW %s не найдены", id)
	}
	return info, nil
}
