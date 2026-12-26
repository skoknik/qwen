// Package ciscowebex — экстрактор записей Cisco Webex webex.com (1-to-1 аналог yt_dlp/extractor/ciscowebex.py).
package ciscowebex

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

func (e *Extractor) Name() string { return "ciscowebex" }

func (e *Extractor) Domains() []string {
	return []string{"webex.com"}
}

var reWebexRec = regexp.MustCompile(`/recordingservice/sites/([^/]+)/recording/playback/([0-9a-fA-F]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWebexRec.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWebexRec.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID записи Webex из %s", u)
	}
	apiURL := fmt.Sprintf("https://%s/webappng/api/v1/recordings/%s/stream?siteurl=%s", u.Host, m[2], url.QueryEscape(m[1]))
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Webex API: %w", err)
	}
	return ParseStreamJSON(raw, m[2], u.String())
}

type webexStream struct {
	RecordName  string  `json:"recordName"`
	HostName    string  `json:"hostName"`
	DurationMS  float64 `json:"duration"`
	DownloadURL string  `json:"downloadRecordingInfo"`
	FallbackHLS string  `json:"fallbackPlaySrc"`
	MP4Stream   string  `json:"mp4StreamOption"`
}

// ParseStreamJSON разбирает JSON Webex recording stream API.
func ParseStreamJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var w webexStream
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, fmt.Errorf("разбор JSON Webex: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      w.RecordName,
		Uploader:   w.HostName,
		Duration:   w.DurationMS / 1000.0,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ciscowebex",
	}
	if w.FallbackHLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: w.FallbackHLS, ManifestURL: w.FallbackHLS,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if w.MP4Stream != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: w.MP4Stream,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Webex %s не найдены", id)
	}
	return info, nil
}
