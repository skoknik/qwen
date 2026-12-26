// Package cloudflarestream — экстрактор Cloudflare Stream (1-to-1 аналог yt_dlp/extractor/cloudflarestream.py).
package cloudflarestream

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "cloudflarestream" }

func (e *Extractor) Domains() []string {
	return []string{"cloudflarestream.com", "videodelivery.net", "watch.cloudflarestream.com", "iframe.videodelivery.net"}
}

var reStreamID = regexp.MustCompile(`^/([0-9a-f]{32})(?:/|$)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reStreamID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reStreamID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Cloudflare Stream из %s", u)
	}
	return BuildInfo(m[1], u.Host, u.String()), nil
}

// BuildInfo строит VideoInfo с HLS и DASH манифестами Cloudflare Stream.
func BuildInfo(id, host, pageURL string) *model.VideoInfo {
	if host == "" {
		host = "videodelivery.net"
	}
	hlsURL := fmt.Sprintf("https://%s/%s/manifest/video.m3u8", host, id)
	dashURL := fmt.Sprintf("https://%s/%s/manifest/video.mpd", host, id)
	thumbURL := fmt.Sprintf("https://%s/%s/thumbnails/thumbnail.jpg", host, id)
	return &model.VideoInfo{
		ID:         id,
		Title:      "Cloudflare Stream " + id,
		Thumbnail:  thumbURL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cloudflarestream",
		Formats: []model.Format{
			{
				ID:          "hls",
				URL:         hlsURL,
				ManifestURL: hlsURL,
				Ext:         "mp4",
				Protocol:    "m3u8",
				HasVideo:    true,
				HasAudio:    true,
				Quality:     10800,
				Label:       "HLS manifest",
			},
			{
				ID:          "dash",
				URL:         dashURL,
				ManifestURL: dashURL,
				Ext:         "mp4",
				Protocol:    "dash",
				HasVideo:    true,
				HasAudio:    true,
				Quality:     10700,
				Label:       "DASH manifest",
			},
		},
	}
}
