// Package theguardian — экстрактор The Guardian theguardian.com (1-to-1 аналог yt_dlp/extractor/theguardian.py).
package theguardian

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

func (e *Extractor) Name() string { return "theguardian" }

func (e *Extractor) Domains() []string {
	return []string{"theguardian.com", "www.theguardian.com"}
}

var reGuardianMedia = regexp.MustCompile(`/(?:video|audio)/\d{4}/[a-z]{3}/\d{1,2}/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGuardianMedia.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGuardianMedia.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug The Guardian из %s", u)
	}
	slug := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("The Guardian page: %w", err)
	}
	return ParseMediaHTML(htmlDoc, slug, u.String())
}

var (
	reGuardianSource = regexp.MustCompile(`(?:data-source|src|contentUrl)["']?\s*[:=]\s*["'](https?://(?:multimedia\.guardianapis\.com|audio\.guim\.co\.uk|cdn\.theguardian\.tv)[^"']+\.(?:mp4|mp3|m3u8)[^"']*)["']`)
	reGuardianYT     = regexp.MustCompile(`https?://(?:www\.)?youtube\.com/embed/([a-zA-Z0-9_-]{11})`)
)

// ParseMediaHTML извлекает видео/подкаст-потоки со страницы The Guardian.
func ParseMediaHTML(htmlDoc, slug, pageURL string) (*model.VideoInfo, error) {
	title := extractor.OGSearchTitle(htmlDoc)
	if title == "" {
		title = "The Guardian " + slug
	}
	info := &model.VideoInfo{
		ID:          slug,
		Title:       title,
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		Uploader:    "The Guardian",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "theguardian",
	}
	seen := map[string]bool{}
	for i, m := range reGuardianSource.FindAllStringSubmatch(htmlDoc, 6) {
		mediaURL := m[1]
		if seen[mediaURL] {
			continue
		}
		seen[mediaURL] = true
		ext := "mp4"
		proto := "https"
		hasVideo := true
		q := 10720
		if strings.Contains(mediaURL, ".mp3") {
			ext = "mp3"
			hasVideo = false
			q = 128
		} else if strings.Contains(mediaURL, ".m3u8") {
			proto = "m3u8"
			q = 11080
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("guardian-%d", i),
			URL:      mediaURL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: hasVideo,
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(info.Formats) == 0 {
		if m := reGuardianYT.FindStringSubmatch(htmlDoc); m != nil {
			info.Formats = append(info.Formats, model.Format{
				ID:       "youtube",
				URL:      "https://www.youtube.com/watch?v=" + m[1],
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки The Guardian %s не найдены", slug)
	}
	return info, nil
}
