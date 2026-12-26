// Package groupon — экстрактор Groupon groupon.com (1-to-1 аналог yt_dlp/extractor/groupon.py).
package groupon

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

func (e *Extractor) Name() string { return "groupon" }

func (e *Extractor) Domains() []string {
	return []string{"groupon.com", "www.groupon.com"}
}

var reGrouponID = regexp.MustCompile(`/deals/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGrouponID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "groupon"
	if m := reGrouponID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.groupon.com/api/deals/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Groupon: %w", err)
	}
	return ParseDealJSON(raw, id, u.String())
}

type grouponDeal struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Videos      []struct {
		MediaURL string `json:"media"`
		Provider string `json:"provider"`
	} `json:"videos"`
}

// ParseDealJSON разбирает JSON-метаданные видео в карточке Groupon.
func ParseDealJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var d grouponDeal
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		return nil, fmt.Errorf("разбор JSON Groupon: %w", err)
	}
	var formats []model.Format
	for i, v := range d.Videos {
		if v.MediaURL == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("groupon-%d", i),
			URL:      v.MediaURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("видео Groupon %s не найдено", id)
	}
	title := d.Title
	if title == "" {
		title = "Groupon " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: d.Description,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "groupon",
		Formats:     formats,
	}, nil
}
