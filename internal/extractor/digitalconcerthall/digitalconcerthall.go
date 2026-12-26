// Package digitalconcerthall — экстрактор Digital Concert Hall (Berliner Philharmoniker) digitalconcerthall.com (1-to-1 аналог yt_dlp/extractor/digitalconcerthall.py).
package digitalconcerthall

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

func (e *Extractor) Name() string { return "digitalconcerthall" }

func (e *Extractor) Domains() []string {
	return []string{"digitalconcerthall.com", "www.digitalconcerthall.com"}
}

var reDCHPath = regexp.MustCompile(`/(?:[a-z]{2}/)?(concert|film|work)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDCHPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDCHPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Digital Concert Hall из %s", u)
	}
	apiURL := fmt.Sprintf("https://api.digitalconcerthall.com/v2/%s/%s/streams", m[1], m[2])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Digital Concert Hall API: %w", err)
	}
	return ParseStreamsJSON(raw, m[2], u.String())
}

type dchStreams struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration_total"`
	Channel     []struct {
		Stream []struct {
			URL     string `json:"url"`
			Format  string `json:"format"`
			Bitrate int    `json:"bitrate"`
		} `json:"stream"`
	} `json:"channel"`
}

// ParseStreamsJSON разбирает JSON api.digitalconcerthall.com/v2/<type>/<id>/streams.
func ParseStreamsJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var s dchStreams
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("разбор JSON Digital Concert Hall: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       s.Title,
		Description: s.Description,
		Duration:    s.Duration,
		Uploader:    "Berliner Philharmoniker",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "digitalconcerthall",
	}
	idx := 0
	for _, ch := range s.Channel {
		for _, st := range ch.Stream {
			if st.URL == "" {
				continue
			}
			proto := "m3u8"
			if st.Format == "dash" {
				proto = "dash"
			}
			info.Formats = append(info.Formats, model.Format{
				ID: fmt.Sprintf("dch-%d", idx), URL: st.URL, ManifestURL: st.URL,
				Ext: "mp4", Protocol: proto, TBR: float64(st.Bitrate), HasVideo: true, HasAudio: true,
				Quality: 10800 + idx,
			})
			idx++
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Digital Concert Hall %s не найдены", id)
	}
	return info, nil
}
