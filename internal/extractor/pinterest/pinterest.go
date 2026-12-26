// Package pinterest — экстрактор Pinterest (1-to-1 аналог yt_dlp/extractor/pinterest.py).
package pinterest

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "pinterest" }

func (e *Extractor) Domains() []string {
	return []string{"pinterest.com", "pin.it", "pinterest.ru", "pinterest.co.uk"}
}

var (
	rePinID  = regexp.MustCompile(`/pin/(\d+)`)
	rePinMP4 = regexp.MustCompile(`"url"\s*:\s*"(https://v1?\.pinimg\.com/videos/[^"]+\.(?:mp4|m3u8))"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePinID.MatchString(u.Path) || strings.Contains(u.Host, "pin.it")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы Pinterest: %w", err)
	}
	id := ""
	if m := rePinID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	return ParseHTML(body, id, u.String())
}

// ParseHTML извлекает видеопотоки Pinterest (.mp4 / .m3u8) из HTML страницы пина.
func ParseHTML(body, id, pageURL string) (*model.VideoInfo, error) {
	title := extractor.OGSearchTitle(body)
	if title == "" {
		title = "Pinterest " + id
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  extractor.OGSearchThumbnail(body),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pinterest",
	}

	seen := map[string]bool{}
	for i, m := range rePinMP4.FindAllStringSubmatch(body, -1) {
		streamURL := m[1]
		if seen[streamURL] {
			continue
		}
		seen[streamURL] = true
		proto := "https"
		fid := fmt.Sprintf("mp4-%d", i)
		q := 10720
		if strings.HasSuffix(streamURL, ".m3u8") {
			proto = "m3u8"
			fid = fmt.Sprintf("hls-%d", i)
			q = 10500
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  q,
			Label:    fid,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео Pinterest %s не найдено", id)
	}
	return info, nil
}
