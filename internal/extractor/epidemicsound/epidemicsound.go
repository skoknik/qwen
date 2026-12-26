// Package epidemicsound — экстрактор Epidemic Sound epidemicsound.com (1-to-1 аналог yt_dlp/extractor/epidemicsound.py).
package epidemicsound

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

func (e *Extractor) Name() string { return "epidemicsound" }

func (e *Extractor) Domains() []string {
	return []string{"epidemicsound.com", "www.epidemicsound.com"}
}

var reEpidemicID = regexp.MustCompile(`/(?:track|sound-effects/tracks)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEpidemicID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reEpidemicID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Epidemic Sound из %s", u)
	}
	apiURL := "https://www.epidemicsound.com/json/track/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Epidemic Sound API: %w", err)
	}
	return ParseTrackJSON(raw, m[1], u.String())
}

type epidemicTrack struct {
	ID         int     `json:"id"`
	KosmosID   string  `json:"kosmosId"`
	Title      string  `json:"title"`
	Length     float64 `json:"length"`
	Cover      string  `json:"cover"`
	Creatives  struct {
		MainArtists []string `json:"mainArtists"`
	} `json:"creatives"`
	Stems map[string]struct {
		LQMP3 string `json:"lqMp3Url"`
		HQMP3 string `json:"mp3Url"`
	} `json:"stems"`
}

// ParseTrackJSON разбирает JSON трека Epidemic Sound API.
func ParseTrackJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var tr epidemicTrack
	if err := json.Unmarshal(data, &tr); err != nil {
		return nil, fmt.Errorf("разбор JSON Epidemic Sound: %w", err)
	}
	id := tr.KosmosID
	if id == "" && tr.ID > 0 {
		id = fmt.Sprintf("%d", tr.ID)
	}
	if id == "" {
		id = fallbackID
	}
	uploader := "Epidemic Sound"
	if len(tr.Creatives.MainArtists) > 0 {
		uploader = tr.Creatives.MainArtists[0]
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      tr.Title,
		Duration:   tr.Length,
		Thumbnail:  tr.Cover,
		Uploader:   uploader,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "epidemicsound",
	}
	for name, st := range tr.Stems {
		if st.HQMP3 != "" {
			info.Formats = append(info.Formats, model.Format{
				ID: name + "-hq", URL: st.HQMP3,
				Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 320,
			})
		}
		if st.LQMP3 != "" {
			info.Formats = append(info.Formats, model.Format{
				ID: name + "-lq", URL: st.LQMP3,
				Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 128,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудио Epidemic Sound %s не найдено", id)
	}
	return info, nil
}
