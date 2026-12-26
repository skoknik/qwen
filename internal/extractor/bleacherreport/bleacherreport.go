// Package bleacherreport — экстрактор Bleacher Report bleacherreport.com (1-to-1 аналог yt_dlp/extractor/bleacherreport.py).
package bleacherreport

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

func (e *Extractor) Name() string { return "bleacherreport" }

func (e *Extractor) Domains() []string {
	return []string{"bleacherreport.com", "www.bleacherreport.com"}
}

var reBRID = regexp.MustCompile(`/videos/([0-9a-f-]{8,})|/articles/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBRID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBRID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Bleacher Report из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://cms.bleacherreport.com/api/v1/videos/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Bleacher Report API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type brResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hlsUrl"`
	MP4         string  `json:"mp4Url"`
}

// ParseVideoJSON разбирает JSON видео Bleacher Report.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp brResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Bleacher Report: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumbnail,
		Uploader:    "Bleacher Report",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bleacherreport",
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
		return nil, fmt.Errorf("потоки Bleacher Report %s не найдены", id)
	}
	return info, nil
}
