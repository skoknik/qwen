// Package rtvcplay — экстрактор RTVCPlay (Колумбия) rtvcplay.co (1-to-1 аналог yt_dlp/extractor/rtvcplay.py).
package rtvcplay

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

func (e *Extractor) Name() string { return "rtvcplay" }

func (e *Extractor) Domains() []string {
	return []string{"rtvcplay.co", "www.rtvcplay.co"}
}

var reRTVCPath = regexp.MustCompile(`^/(?:peliculas-ficcion|peliculas-documentales|series-ficcion|series-documentales|cortometrajes)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTVCPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTVCPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug RTVCPlay из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("RTVCPlay HTML: %w", err)
	}
	return ParseInitialStateHTML(body, m[1], u.String())
}

var (
	reRTVCStream = regexp.MustCompile(`https?://[^"'\s]+\.m3u8(?:\?[^"'\s]*)?`)
	reRTVCLD     = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?\})</script>`)
)

type rtvcLD struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Image       string `json:"image"`
}

// ParseInitialStateHTML извлекает метаданные и HLS-поток RTVCPlay.
func ParseInitialStateHTML(html []byte, slug, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         slug,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "rtvcplay",
	}
	if m := reRTVCLD.FindSubmatch(html); m != nil {
		var ld rtvcLD
		if err := json.Unmarshal(m[1], &ld); err == nil {
			info.Title = ld.Name
			info.Description = ld.Description
			info.Thumbnail = ld.Image
		}
	}
	if m := reRTVCStream.Find(html); m != nil {
		u := string(m)
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: u, ManifestURL: u,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("поток RTVCPlay %s не найден", slug)
	}
	return info, nil
}
