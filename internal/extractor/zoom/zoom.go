// Package zoom — экстрактор облачных записей Zoom zoom.us (1-to-1 аналог yt_dlp/extractor/zoom.py).
package zoom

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

func (e *Extractor) Name() string { return "zoom" }

func (e *Extractor) Domains() []string {
	return []string{"zoom.us", "us02web.zoom.us", "us06web.zoom.us"}
}

var reZoomID = regexp.MustCompile(`/rec/(?:play|share)/([A-Za-z0-9._-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZoomID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reZoomID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID записи Zoom из %s", u)
	}
	id := m[1]
	apiURL := "https://" + u.Host + "/nws/recording/1.0/play/info/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Zoom API: %w", err)
	}
	return ParseRecordingJSON(raw, id, u.String())
}

type zoomResp struct {
	Result struct {
		Meet struct {
			Topic string `json:"topic"`
		} `json:"meet"`
		Recording struct {
			Duration float64 `json:"duration"`
		} `json:"recording"`
		ViewMP4       string `json:"viewMp4Withshare"`
		ViewMP4Single string `json:"viewMp4Url"`
		TranscriptURL string `json:"transcriptUrl"`
	} `json:"result"`
}

// ParseRecordingJSON разбирает JSON облачной записи Zoom.
func ParseRecordingJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp zoomResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Zoom: %w", err)
	}
	r := resp.Result
	info := &model.VideoInfo{
		ID:         id,
		Title:      r.Meet.Topic,
		Duration:   r.Recording.Duration,
		Uploader:   "Zoom",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "zoom",
	}
	if r.ViewMP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-shared",
			URL:      r.ViewMP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if r.ViewMP4Single != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-speaker",
			URL:      r.ViewMP4Single,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if r.TranscriptURL != "" {
		info.Subtitles = append(info.Subtitles, model.Subtitle{
			Lang: "en",
			URL:  r.TranscriptURL,
			Ext:  "vtt",
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Zoom %s не найдены", id)
	}
	return info, nil
}
