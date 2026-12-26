// Package abcotvs — экстрактор ABC Owned TV Stations (1-to-1 аналог yt_dlp/extractor/abcotvs.py).
package abcotvs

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

func (e *Extractor) Name() string { return "abcotvs" }

func (e *Extractor) Domains() []string {
	return []string{"abc7.com", "abc7ny.com", "abc7chicago.com", "abc13.com", "6abc.com"}
}

var reABCOTVID = regexp.MustCompile(`/(\d{6,})/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reABCOTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reABCOTVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ABCOTVS из %s", u)
	}
	id := m[1]
	apiURL := "https://api.abcotvs.com/v2/content?id=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ABCOTVS API: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type abcotvResp struct {
	ID          json.Number `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Duration    float64     `json:"length"`
	Image       string      `json:"image"`
	M3U8        string      `json:"m3u8"`
	MP4         string      `json:"mp4"`
}

// ParseContentJSON разбирает JSON видео ABC Owned TV Stations.
func ParseContentJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp abcotvResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON ABCOTVS: %w", err)
	}
	id := resp.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Image,
		Uploader:    "ABC Owned TV Stations",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "abcotvs",
	}
	if resp.M3U8 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      resp.M3U8,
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
		return nil, fmt.Errorf("потоки ABCOTVS %s не найдены", id)
	}
	return info, nil
}
