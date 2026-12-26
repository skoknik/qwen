// Package comedycentral — экстрактор Comedy Central cc.com (1-to-1 аналог yt_dlp/extractor/comedycentral.py).
package comedycentral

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

func (e *Extractor) Name() string { return "comedycentral" }

func (e *Extractor) Domains() []string {
	return []string{"cc.com", "www.cc.com", "comedycentral.com", "www.comedycentral.com"}
}

var reCCID = regexp.MustCompile(`/(?:video-clips|episodes)/([a-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCCID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCCID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Comedy Central из %s", u)
	}
	id := m[1]
	apiURL := "https://media.mtvnservices.com/pmt/e1/access/index.html?uri=mgid:arc:video:comedycentral.com:" + id + "&configtype=edge"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ComedyCentral API: %w", err)
	}
	return ParseFeedJSON(raw, id, u.String())
}

type ccFeed struct {
	Feed struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Items       []struct {
			Duration int    `json:"duration"`
			MediaURL string `json:"mediaUrl"`
		} `json:"items"`
	} `json:"feed"`
}

// ParseFeedJSON разбирает JSON-ленту Comedy Central.
func ParseFeedJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var f ccFeed
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("разбор JSON ComedyCentral: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       f.Feed.Title,
		Description: f.Feed.Description,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "comedycentral",
	}
	for i, it := range f.Feed.Items {
		if it.MediaURL == "" {
			continue
		}
		if info.Duration == 0 && it.Duration > 0 {
			info.Duration = it.Duration
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("cc-%d", i),
			URL:      it.MediaURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ComedyCentral %s не найдены", id)
	}
	return info, nil
}
