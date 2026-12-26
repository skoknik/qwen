// Package nfhsnetwork — экстрактор NFHS Network (школьный спорт США) nfhsnetwork.com (1-to-1 аналог yt_dlp/extractor/nfhsnetwork.py).
package nfhsnetwork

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

func (e *Extractor) Name() string { return "nfhsnetwork" }

func (e *Extractor) Domains() []string {
	return []string{"nfhsnetwork.com", "www.nfhsnetwork.com"}
}

var reNFHSPath = regexp.MustCompile(`/events/[^/]+/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNFHSPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "nfhsnetwork"
	if m := reNFHSPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://cfunity.nfhsnetwork.com/v2/game_or_event/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("NFHSNetwork: %w", err)
	}
	return ParseEventJSON(raw, id, u.String())
}

type nfhsEvent struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Thumbnail   string `json:"thumbnail_url"`
	Publishers  []struct {
		Broadcasts []struct {
			VideoURL string `json:"video_url"`
		} `json:"broadcasts"`
	} `json:"publishers"`
}

// ParseEventJSON разбирает JSON-метаданные спортивной трансляции NFHS Network.
func ParseEventJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var ev nfhsEvent
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		return nil, fmt.Errorf("разбор JSON NFHSNetwork: %w", err)
	}
	var formats []model.Format
	idx := 0
	for _, pub := range ev.Publishers {
		for _, bc := range pub.Broadcasts {
			if bc.VideoURL == "" {
				continue
			}
			formats = append(formats, model.Format{
				ID:       fmt.Sprintf("nfhs-%d", idx),
				URL:      bc.VideoURL,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080 - idx*100,
			})
			idx++
		}
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки NFHSNetwork %s не найдены", id)
	}
	title := ev.Title
	if title == "" {
		title = "NFHS Network " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ev.Description,
		Thumbnail:   ev.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nfhsnetwork",
		Formats:     formats,
	}, nil
}
