// Package polskieradio — экстрактор Polskie Radio (Польша) polskieradio.pl (1-to-1 аналог yt_dlp/extractor/polskieradio.py).
package polskieradio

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

func (e *Extractor) Name() string { return "polskieradio" }

func (e *Extractor) Domains() []string {
	return []string{"polskieradio.pl", "www.polskieradio.pl", "polskieradio24.pl", "jedynka.polskieradio.pl", "trojka.polskieradio.pl"}
}

var rePRID = regexp.MustCompile(`/(?:Artykul|artykul|audycja)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePRID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePRID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Polskie Radio из %s", u)
	}
	apiURL := "https://apipodcast.polskieradio.pl/api/v1/episodes/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Polskie Radio API: %w", err)
	}
	return ParseEpisodeJSON(raw, m[1], u.String())
}

type prEpisode struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Length      float64 `json:"length"`
	Image       string  `json:"image"`
	URL         string  `json:"url"`
}

// ParseEpisodeJSON разбирает JSON выпуска Polskie Radio.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var ep prEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Polskie Radio: %w", err)
	}
	id := ep.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Length,
		Thumbnail:   ep.Image,
		Uploader:    "Polskie Radio",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "polskieradio",
	}
	if ep.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "audio", URL: ep.URL,
			Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 256,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудио Polskie Radio %s не найдено", id)
	}
	return info, nil
}
