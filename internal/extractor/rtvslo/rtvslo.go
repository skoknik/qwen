// Package rtvslo — экстрактор RTV Slovenija 365.rtvslo.si (1-to-1 аналог yt_dlp/extractor/rtvslo.py).
package rtvslo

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

func (e *Extractor) Name() string { return "rtvslo" }

func (e *Extractor) Domains() []string {
	return []string{"365.rtvslo.si", "rtvslo.si", "www.rtvslo.si"}
}

var reRTVSloID = regexp.MustCompile(`/(?:arhiv|posnetek)/[^/?#]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTVSloID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTVSloID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID RTV Slovenija из %s", u)
	}
	apiURL := "https://api.rtvslo.si/ava/getRecordingDrm/" + m[1] + "?client_id=82013fb3a531d5414f478747c1aca622"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("RTV Slovenija API: %w", err)
	}
	return ParseRecordingJSON(raw, m[1], u.String())
}

type rtvsloResp struct {
	Response struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		ShowName    string  `json:"showName"`
		Addons      struct {
			HLS string `json:"hls"`
		} `json:"addHeaders"`
		MediaFiles []struct {
			Streams struct {
				HTTPS string `json:"https"`
				HLS   string `json:"hlssec"`
			} `json:"streams"`
			Height int `json:"height"`
		} `json:"mediaFiles"`
	} `json:"response"`
}

// ParseRecordingJSON разбирает JSON api.rtvslo.si/ava/getRecordingDrm/<id>.
func ParseRecordingJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r rtvsloResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON RTV Slovenija: %w", err)
	}
	resp := r.Response
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Series:      resp.ShowName,
		Description: resp.Description,
		Duration:    resp.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rtvslo",
	}
	for i, mf := range resp.MediaFiles {
		if mf.Streams.HLS != "" {
			info.Formats = append(info.Formats, model.Format{
				ID: fmt.Sprintf("hls-%d", i), URL: mf.Streams.HLS, ManifestURL: mf.Streams.HLS,
				Ext: "mp4", Protocol: "m3u8", Height: mf.Height, HasVideo: true, HasAudio: true,
				Quality: 10000 + mf.Height + 50,
			})
		}
		if mf.Streams.HTTPS != "" {
			info.Formats = append(info.Formats, model.Format{
				ID: fmt.Sprintf("mp4-%d", i), URL: mf.Streams.HTTPS,
				Ext: "mp4", Protocol: "https", Height: mf.Height, HasVideo: true, HasAudio: true,
				Quality: 10000 + mf.Height,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки RTV Slovenija %s не найдены", id)
	}
	return info, nil
}
