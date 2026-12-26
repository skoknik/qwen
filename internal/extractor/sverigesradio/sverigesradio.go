// Package sverigesradio — экстрактор Sveriges Radio sverigesradio.se (1-to-1 аналог yt_dlp/extractor/sverigesradio.py).
package sverigesradio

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

func (e *Extractor) Name() string { return "sverigesradio" }

func (e *Extractor) Domains() []string {
	return []string{"sverigesradio.se", "www.sverigesradio.se"}
}

var reSRID = regexp.MustCompile(`/(?:avsnitt|artikel)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSRID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSRID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Sveriges Radio из %s", u)
	}
	apiURL := "https://sverigesradio.se/sida/playerajax/getaudiourl?id=" + m[1] + "&type=episode&quality=high&format=iis"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Sveriges Radio API: %w", err)
	}
	return ParseAudioJSON(raw, m[1], u.String())
}

type srAudio struct {
	AudioURL string  `json:"audioUrl"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
}

// ParseAudioJSON разбирает JSON getaudiourl Sveriges Radio.
func ParseAudioJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var a srAudio
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("разбор JSON Sveriges Radio: %w", err)
	}
	if a.AudioURL == "" {
		return nil, fmt.Errorf("аудиопоток Sveriges Radio %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      a.Title,
		Duration:   a.Duration,
		Uploader:   "Sveriges Radio",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "sverigesradio",
		Formats: []model.Format{{
			ID: "audio-high", URL: a.AudioURL,
			Ext: "m4a", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 192,
		}},
	}, nil
}
