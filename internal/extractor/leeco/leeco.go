// Package leeco — экстрактор LeEco / Letv le.com (1-to-1 аналог yt_dlp/extractor/leeco.py).
package leeco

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

func (e *Extractor) Name() string { return "leeco" }

func (e *Extractor) Domains() []string {
	return []string{"le.com", "www.le.com", "letv.com", "www.letv.com"}
}

var reLeecoPath = regexp.MustCompile(`/ptv/vplay/(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLeecoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "leeco"
	if m := reLeecoPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://player-pc.le.com/mms/out/video/playJson?id=%s&platid=1&splatid=101&format=1", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("LeEco: %w", err)
	}
	return ParsePlayJSON(raw, id, u.String())
}

type leecoPlay struct {
	Msgs struct {
		PlayURL struct {
			Title    string  `json:"title"`
			Duration float64 `json:"duration"`
			Pic      string  `json:"pic"`
			Domain   []string `json:"domain"`
			Dispatch map[string][]string `json:"dispatch"`
		} `json:"playurl"`
	} `json:"msgs"`
}

// ParsePlayJSON разбирает JSON-ответ playJson LeEco.
func ParsePlayJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p leecoPlay
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON LeEco: %w", err)
	}
	domain := ""
	if len(p.Msgs.PlayURL.Domain) > 0 {
		domain = p.Msgs.PlayURL.Domain[0]
	}
	var formats []model.Format
	idx := 0
	for q, paths := range p.Msgs.PlayURL.Dispatch {
		if len(paths) == 0 || paths[0] == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       q,
			URL:      domain + paths[0],
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - idx*100,
		})
		idx++
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки LeEco %s не найдены", id)
	}
	title := p.Msgs.PlayURL.Title
	if title == "" {
		title = "LeEco " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   p.Msgs.PlayURL.Duration,
		Thumbnail:  p.Msgs.PlayURL.Pic,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "leeco",
		Formats:    formats,
	}, nil
}
