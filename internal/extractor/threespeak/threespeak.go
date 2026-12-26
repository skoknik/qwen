// Package threespeak — экстрактор 3Speak 3speak.tv (1-to-1 аналог yt_dlp/extractor/threespeak.py).
package threespeak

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

func (e *Extractor) Name() string { return "threespeak" }

func (e *Extractor) Domains() []string {
	return []string{"3speak.tv", "www.3speak.tv", "3speak.co", "3speak.online"}
}

var (
	reThreeSpeakOG   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reThreeSpeakM3U8 = regexp.MustCompile(`https?://[^"'\s<>]+\.m3u8(?:\?[^"'\s<>]*)?`)
	reThreeSpeakIPFS = regexp.MustCompile(`ipfs://([A-Za-z0-9]+)/manifest\.m3u8`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return strings.HasPrefix(u.Path, "/watch") && u.Query().Get("v") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("v")
	if id == "" {
		id = "threespeak"
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("3Speak: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает HLS/IPFS поток со страницы 3Speak.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	stream := reThreeSpeakM3U8.FindString(body)
	if stream == "" {
		if m := reThreeSpeakIPFS.FindStringSubmatch(body); m != nil {
			stream = fmt.Sprintf("https://ipfs-3speak.b-cdn.net/ipfs/%s/manifest.m3u8", m[1])
		}
	}
	if stream == "" {
		return nil, fmt.Errorf("поток 3Speak %s не найден", id)
	}
	title := "3Speak " + id
	if m := reThreeSpeakOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	uploader := ""
	if parts := strings.SplitN(id, "/", 2); len(parts) == 2 {
		uploader = parts[0]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   uploader,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "threespeak",
		Formats: []model.Format{{
			ID:       "threespeak-hls",
			URL:      html.UnescapeString(stream),
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
