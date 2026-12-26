// Package elonet — экстрактор Elonet / KAVI elonet.finna.fi (1-to-1 аналог yt_dlp/extractor/elonet.py).
package elonet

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

func (e *Extractor) Name() string { return "elonet" }

func (e *Extractor) Domains() []string {
	return []string{"elonet.finna.fi", "www.elonet.finna.fi"}
}

var reElonetPath = regexp.MustCompile(`/Record/(kavi\.elonet_elokuva_\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reElonetPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "elonet"
	if m := reElonetPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Elonet: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reElonetSources = regexp.MustCompile(`data-video-sources="(\[.*?\])"`)
var reElonetTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)

type elonetSource struct {
	Src  string `json:"src"`
	Type string `json:"type"`
}

// ParsePageHTML разбирает data-video-sources архива Elonet Finna.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reElonetSources.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("источники Elonet %s не найдены", id)
	}
	var srcs []elonetSource
	if err := json.Unmarshal([]byte(m[1]), &srcs); err != nil {
		return nil, fmt.Errorf("разбор JSON Elonet: %w", err)
	}
	var formats []model.Format
	for i, s := range srcs {
		if s.Src == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("elonet-%d", i),
			URL:      s.Src,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Elonet %s не найдены", id)
	}
	title := "Elonet " + id
	if tm := reElonetTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "elonet",
		Formats:    formats,
	}, nil
}
