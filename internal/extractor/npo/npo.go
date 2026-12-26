// Package npo — экстрактор NPO Start / NPO Plus npostart.nl (1-to-1 аналог yt_dlp/extractor/npo.py).
package npo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "npo" }

func (e *Extractor) Domains() []string {
	return []string{"npostart.nl", "www.npostart.nl", "npo.nl", "www.npo.nl"}
}

var reNPOID = regexp.MustCompile(`\b([A-Z]{2,5}_[0-9]{6,})\b`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNPOID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNPOID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь NPO PRID из %s", u)
	}
	id := m[1]
	apiURL := "https://www.npostart.nl/api/media/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NPO API: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type npoMedia struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
	Series      string `json:"seriesTitle"`
	Image       string `json:"image"`
	Streams     []struct {
		URL  string `json:"url"`
		Type string `json:"type"`
	} `json:"streams"`
}

// ParseMediaJSON разбирает JSON-метаданные и потоки NPO Start.
func ParseMediaJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var m npoMedia
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON NPO: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       m.Title,
		Description: m.Description,
		Duration:    float64(m.Duration),
		Series:      m.Series,
		Thumbnail:   m.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "npo",
	}
	for i, s := range m.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(s.URL, ".m3u8") || strings.EqualFold(s.Type, "hls") {
			proto = "m3u8"
		} else if strings.Contains(s.URL, ".mpd") || strings.EqualFold(s.Type, "dash") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("npo-%d", i),
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки NPO %s не найдены", id)
	}
	return info, nil
}
