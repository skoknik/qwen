// Package ufctv — экстрактор UFC Fight Pass / UFC TV (1-to-1 аналог yt_dlp/extractor/ufctv.py).
package ufctv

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

func (e *Extractor) Name() string { return "ufctv" }

func (e *Extractor) Domains() []string {
	return []string{"ufcfightpass.com", "www.ufcfightpass.com", "ufc.tv", "www.ufc.tv"}
}

var reUFCID = regexp.MustCompile(`/(?:video|live)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUFCID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reUFCID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID UFC TV из %s", u)
	}
	id := m[1]
	apiURL := "https://dce-frontoffice.imggaming.com/api/v2/vod/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("UFC TV API: %w", err)
	}
	return ParseVODJSON(raw, id, u.String())
}

type ufcResp struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnailUrl"`
	HLS         string  `json:"hlsUrl"`
}

// ParseVODJSON разбирает JSON VOD API UFC Fight Pass.
func ParseVODJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp ufcResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON UFC TV: %w", err)
	}
	id := fallbackID
	if resp.ID > 0 {
		id = fmt.Sprintf("%d", resp.ID)
	}
	if resp.HLS == "" {
		return nil, fmt.Errorf("поток UFC TV %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumbnail,
		Uploader:    "UFC Fight Pass",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ufctv",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
