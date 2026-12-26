// Package loom — экстрактор Loom (1-to-1 аналог yt_dlp/extractor/loom.py).
package loom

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

func (e *Extractor) Name() string { return "loom" }

func (e *Extractor) Domains() []string {
	return []string{"loom.com"}
}

var reLoomID = regexp.MustCompile(`^/(?:share|embed)/([0-9a-f]{32})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLoomID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLoomID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Loom из %s", u)
	}
	id := m[1]
	pageHTML, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, err
	}
	title := extractor.OGSearchTitle(pageHTML)
	thumb := extractor.OGSearchThumbnail(pageHTML)

	raw, err := opts.Client.GetContext(ctx, "https://www.loom.com/api/campaigns/sessions/"+id+"/transcoded-url", map[string]string{
		"Referer": u.String(),
	})
	if err != nil {
		return nil, fmt.Errorf("Loom transcoded-url API: %w", err)
	}
	return ParseTranscoded(raw, id, title, thumb, u.String())
}

type loomResp struct {
	URL string `json:"url"`
}

// ParseTranscoded разбирает JSON ответа /transcoded-url Loom.
func ParseTranscoded(data []byte, id, title, thumb, pageURL string) (*model.VideoInfo, error) {
	var lr loomResp
	if err := json.Unmarshal(data, &lr); err != nil {
		return nil, fmt.Errorf("разбор JSON Loom: %w", err)
	}
	if lr.URL == "" {
		return nil, fmt.Errorf("URL видео Loom не найден")
	}
	if title == "" {
		title = "Loom " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "loom",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      lr.URL,
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
			Label:    "transcoded mp4",
		}},
	}, nil
}
