// Package crooksandliars — экстрактор Crooks and Liars crooksandliars.com (1-to-1 аналог yt_dlp/extractor/crooksandliars.py).
package crooksandliars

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

func (e *Extractor) Name() string { return "crooksandliars" }

func (e *Extractor) Domains() []string {
	return []string{"crooksandliars.com", "embed.crooksandliars.com"}
}

var reEmbedID = regexp.MustCompile(`/(?:embed|v)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEmbedID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "cl"
	if m := reEmbedID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://embed.crooksandliars.com/v/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CrooksAndLiars: %w", err)
	}
	return ParseManifestJSON(raw, id, u.String())
}

type clManifest struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Author      string  `json:"author"`
	Flavors     []struct {
		ID   string `json:"id"`
		Mime string `json:"mime"`
		URL  string `json:"url"`
	} `json:"flavors"`
}

// ParseManifestJSON разбирает JSON-манифест плеера Crooks and Liars.
func ParseManifestJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m clManifest
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON CrooksAndLiars: %w", err)
	}
	var formats []model.Format
	for i, fl := range m.Flavors {
		if fl.URL == "" {
			continue
		}
		ext := "mp4"
		if fl.Mime == "video/webm" {
			ext = "webm"
		}
		fid := fl.ID
		if fid == "" {
			fid = fmt.Sprintf("cl-%d", i+1)
		}
		formats = append(formats, model.Format{
			ID:       fid,
			URL:      fl.URL,
			Ext:      ext,
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки CrooksAndLiars %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "Crooks and Liars " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Duration:    m.Duration,
		Thumbnail:   m.Poster,
		Uploader:    m.Author,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "crooksandliars",
		Formats:     formats,
	}, nil
}
