// Package peekvids — экстрактор PeekVids peekvids.com (1-to-1 аналог yt_dlp/extractor/peekvids.py).
package peekvids

import (
	"context"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "peekvids" }

func (e *Extractor) Domains() []string {
	return []string{"peekvids.com", "www.peekvids.com", "playvids.com", "www.playvids.com"}
}

var (
	rePeekVidsID  = regexp.MustCompile(`/(?:v|watch)/([A-Za-z0-9_-]+)`)
	rePeekVidsOG  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	rePeekVidsSrc = regexp.MustCompile(`https?://[^"'\s<>]+\.(?:mp4|m3u8)(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePeekVidsID.MatchString(u.Path) || (strings.HasPrefix(u.Path, "/watch") && u.Query().Get("v") != "")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("v")
	if id == "" {
		if m := rePeekVidsID.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		} else {
			id = "peekvids"
		}
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PeekVids: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает метаданные и поток со страницы PeekVids / PlayVids.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	src := rePeekVidsSrc.FindString(body)
	if src == "" {
		return nil, fmt.Errorf("поток PeekVids %s не найден", id)
	}
	ext, proto := "mp4", "https"
	if strings.Contains(src, ".m3u8") {
		ext, proto = "m3u8", "m3u8_native"
	}
	title := "PeekVids " + id
	if m := rePeekVidsOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "peekvids",
		Formats: []model.Format{{
			ID:       "peekvids-" + ext,
			URL:      html.UnescapeString(src),
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
