// Package ina — экстрактор INA ina.fr (1-to-1 аналог yt_dlp/extractor/ina.py).
package ina

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "ina" }

func (e *Extractor) Domains() []string {
	return []string{"ina.fr", "www.ina.fr"}
}

var reINAID = regexp.MustCompile(`/(?:video|audio|ina-eclaire-actu/video)/([A-Za-z0-9_]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reINAID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reINAID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID INA из %s", u)
	}
	id := m[1]
	apiURL := "https://player.ina.fr/notices/" + id + ".mrss"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("INA MRSS API: %w", err)
	}
	return ParseMRSS(raw, id, u.String())
}

type inaRSS struct {
	Title       string `xml:"channel>item>title"`
	Description string `xml:"channel>item>description"`
	Contents    []struct {
		URL      string  `xml:"url,attr"`
		Duration float64 `xml:"duration,attr"`
		Height   int     `xml:"height,attr"`
		Width    int     `xml:"width,attr"`
	} `xml:"channel>item>content"`
}

// ParseMRSS разбирает MRSS-фид архива INA.fr.
func ParseMRSS(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var rss inaRSS
	if err := xml.Unmarshal(data, &rss); err != nil {
		return nil, fmt.Errorf("разбор MRSS INA: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       rss.Title,
		Description: rss.Description,
		Uploader:    "INA",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ina",
	}
	for i, c := range rss.Contents {
		if c.URL == "" {
			continue
		}
		if info.Duration == 0 && c.Duration > 0 {
			info.Duration = c.Duration
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("ina-%d", i),
			URL:      c.URL,
			Ext:      "mp4",
			Protocol: "https",
			Width:    c.Width,
			Height:   c.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + c.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки INA %s не найдены", id)
	}
	return info, nil
}
