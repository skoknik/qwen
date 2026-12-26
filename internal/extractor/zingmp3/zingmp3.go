// Package zingmp3 — экстрактор Zing MP3 zingmp3.vn (1-to-1 аналог yt_dlp/extractor/zingmp3.py).
package zingmp3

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

func (e *Extractor) Name() string { return "zingmp3" }

func (e *Extractor) Domains() []string {
	return []string{"zingmp3.vn", "mp3.zing.vn", "m.zingmp3.vn"}
}

var reZingID = regexp.MustCompile(`/(?:bai-hat|video-clip|album)/[^/]+/([A-Za-z0-9]+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZingID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reZingID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Zing MP3 из %s", u)
	}
	apiURL := "https://zingmp3.vn/api/v2/song/get/streaming?id=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Zing MP3 API: %w", err)
	}
	return ParseStreamingJSON(raw, m[1], u.String())
}

type zingResp struct {
	Data struct {
		Title    string            `json:"title"`
		Artists  string            `json:"artistsNames"`
		Duration float64           `json:"duration"`
		Thumb    string            `json:"thumbnailM"`
		Streams  map[string]string `json:"streaming"`
	} `json:"data"`
}

// ParseStreamingJSON разбирает JSON zingmp3.vn/api/v2/song/get/streaming.
func ParseStreamingJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r zingResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Zing MP3: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      r.Data.Title,
		Uploader:   r.Data.Artists,
		Duration:   r.Data.Duration,
		Thumbnail:  r.Data.Thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "zingmp3",
	}
	for k, u := range r.Data.Streams {
		if u == "" || u == "VIP" {
			continue
		}
		q := 128
		if k == "320" {
			q = 320
		}
		info.Formats = append(info.Formats, model.Format{
			ID: "mp3-" + k, URL: u,
			Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки Zing MP3 %s не найдены", id)
	}
	return info, nil
}
