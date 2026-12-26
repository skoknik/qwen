// Package bunnycdn — экстрактор Bunny Stream iframe.mediadelivery.net (1-to-1 аналог yt_dlp/extractor/bunnycdn.py).
package bunnycdn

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

func (e *Extractor) Name() string { return "bunnycdn" }

func (e *Extractor) Domains() []string {
	return []string{"iframe.mediadelivery.net", "video.bunnycdn.com"}
}

var reBunnyPath = regexp.MustCompile(`/(?:embed|play)/(\d+)/([a-f0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBunnyPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBunnyPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь libraryId/videoId BunnyCDN из %s", u)
	}
	id := m[2]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("BunnyCDN embed: %w", err)
	}
	return ParseEmbedHTML(htmlDoc, id, u.String())
}

var (
	reBunnyM3U8 = regexp.MustCompile(`https?://[^"'\\]+/playlist\.m3u8[^"'\\]*`)
	reBunnyMP4  = regexp.MustCompile(`https?://[^"'\\]+/play_(\d+)p\.mp4[^"'\\]*`)
)

// ParseEmbedHTML извлекает HLS и MP4 потоки из embed-страницы Bunny Stream.
func ParseEmbedHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bunnycdn",
	}
	if m3u8 := reBunnyM3U8.FindString(htmlDoc); m3u8 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "bunny-hls",
			URL:      m3u8,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, m := range reBunnyMP4.FindAllStringSubmatch(htmlDoc, -1) {
		height := 0
		fmt.Sscanf(m[1], "%d", &height)
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("bunny-%dp-%d", height, i),
			URL:      m[0],
			Ext:      "mp4",
			Protocol: "https",
			Height:   height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки BunnyCDN %s не найдены", id)
	}
	return info, nil
}
