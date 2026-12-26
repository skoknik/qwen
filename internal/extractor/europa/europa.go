// Package europa — экстрактор European Commission Audiovisual Service audiovisual.ec.europa.eu (1-to-1 аналог yt_dlp/extractor/europa.py).
package europa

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

func (e *Extractor) Name() string { return "europa" }

func (e *Extractor) Domains() []string {
	return []string{"audiovisual.ec.europa.eu", "ec.europa.eu"}
}

var reEuropaPath = regexp.MustCompile(`/(?:en|fr|de)/video/(I-\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEuropaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "europa"
	if m := reEuropaPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://audiovisual.ec.europa.eu/api/video/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Europa: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type europaMedia struct {
	Title       string  `json:"title"`
	Description string  `json:"summary"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	Streams     []struct {
		URL  string `json:"url"`
		Lang string `json:"lang"`
	} `json:"streams"`
}

// ParseMediaJSON разбирает JSON-метаданные видео Еврокомиссии.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m europaMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Europa: %w", err)
	}
	var formats []model.Format
	for i, s := range m.Streams {
		if s.URL == "" {
			continue
		}
		fid := s.Lang
		if fid == "" {
			fid = fmt.Sprintf("eu-%d", i)
		}
		formats = append(formats, model.Format{
			ID:       fid,
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*50,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Europa %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "Europa " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Duration:    m.Duration,
		Thumbnail:   m.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "europa",
		Formats:     formats,
	}, nil
}
