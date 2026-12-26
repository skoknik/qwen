// Package radiode — экстрактор radio.de / radio.net (1-to-1 аналог yt_dlp/extractor/radiode.py).
package radiode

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

func (e *Extractor) Name() string { return "radiode" }

func (e *Extractor) Domains() []string {
	return []string{"radio.de", "www.radio.de", "radio.net", "www.radio.net"}
}

var reRadioDePath = regexp.MustCompile(`/s/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRadioDePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "radiode"
	if m := reRadioDePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://prod.radio-api.net/stations/details?stationIds=%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("radio.de: %w", err)
	}
	return ParseStationJSON(raw, id, u.String())
}

type radioStation struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Logo        string `json:"logo300x300"`
	Streams     []struct {
		URL         string `json:"url"`
		ContentFormat string `json:"contentFormat"`
	} `json:"streams"`
}

// ParseStationJSON разбирает JSON-метаданные онлайн-радиостанции radio.de.
func ParseStationJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var st radioStation
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return nil, fmt.Errorf("разбор JSON radio.de: %w", err)
	}
	var formats []model.Format
	for i, s := range st.Streams {
		if s.URL == "" {
			continue
		}
		ext := "mp3"
		if s.ContentFormat == "AAC" {
			ext = "aac"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("stream-%d", i),
			URL:      s.URL,
			Ext:      ext,
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192 - i*32,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки radio.de %s не найдены", id)
	}
	title := st.Name
	if title == "" {
		title = "radio.de " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: st.Description,
		Thumbnail:   st.Logo,
		IsLive:      true,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "radiode",
		Formats:     formats,
	}, nil
}
