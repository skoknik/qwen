// Package sapo — экстрактор SAPO Vídeos videos.sapo.pt (1-to-1 аналог yt_dlp/extractor/sapo.py).
package sapo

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

func (e *Extractor) Name() string { return "sapo" }

func (e *Extractor) Domains() []string {
	return []string{"videos.sapo.pt", "videos.sapo.ao", "videos.sapo.mz", "videos.sapo.cv"}
}

var reSapoID = regexp.MustCompile(`^/([A-Za-z0-9]{20})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSapoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "sapo"
	if m := reSapoID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://rd3.videos.sapo.pt/%s/metadata?format=json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Sapo: %w", err)
	}
	return ParseMetaJSON(raw, id, u.String())
}

type sapoMeta struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Author      string  `json:"author"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MP4HD       string  `json:"mp4_hd"`
	MP4SD       string  `json:"mp4_sd"`
}

// ParseMetaJSON разбирает JSON-метаданные видео SAPO Vídeos.
func ParseMetaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m sapoMeta
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Sapo: %w", err)
	}
	var formats []model.Format
	if m.MP4HD != "" {
		formats = append(formats, model.Format{
			ID:       "sapo-hd",
			URL:      m.MP4HD,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if m.MP4SD != "" {
		formats = append(formats, model.Format{
			ID:       "sapo-sd",
			URL:      m.MP4SD,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10480,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Sapo %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "SAPO " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Uploader:    m.Author,
		Duration:    m.Duration,
		Thumbnail:   m.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "sapo",
		Formats:     formats,
	}, nil
}
