// Package amazonminitv — экстрактор Amazon miniTV amazon.in/minitv (1-to-1 аналог yt_dlp/extractor/amazonminitv.py).
package amazonminitv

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

func (e *Extractor) Name() string { return "amazonminitv" }

func (e *Extractor) Domains() []string {
	return []string{"amazon.in", "www.amazon.in"}
}

var reMiniTVID = regexp.MustCompile(`/minitv/tp/([0-9a-f-]{8,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMiniTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMiniTVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Amazon miniTV из %s", u)
	}
	id := m[1]
	apiURL := "https://www.amazon.in/minitv/api/v1/playback/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Amazon miniTV API: %w", err)
	}
	return ParsePlaybackJSON(raw, id, u.String())
}

type miniTVResp struct {
	Title       string  `json:"name"`
	Description string  `json:"synopsis"`
	Duration    float64 `json:"durationInSeconds"`
	DASH        string  `json:"dashManifestUrl"`
	HLS         string  `json:"hlsManifestUrl"`
}

// ParsePlaybackJSON разбирает JSON воспроизведения Amazon miniTV.
func ParsePlaybackJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp miniTVResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Amazon miniTV: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Uploader:    "Amazon miniTV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "amazonminitv",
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
	if resp.DASH != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      resp.DASH,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  10900,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Amazon miniTV %s не найдены", id)
	}
	return info, nil
}
