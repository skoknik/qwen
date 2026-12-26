// Package clipchamp — экстрактор Microsoft Clipchamp clipchamp.com (1-to-1 аналог yt_dlp/extractor/clipchamp.py).
package clipchamp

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

func (e *Extractor) Name() string { return "clipchamp" }

func (e *Extractor) Domains() []string {
	return []string{"clipchamp.com", "www.clipchamp.com", "app.clipchamp.com"}
}

var reClipchampID = regexp.MustCompile(`/watch/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reClipchampID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reClipchampID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Clipchamp из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Clipchamp HTML: %w", err)
	}
	return ParseNextDataHTML(body, m[1], u.String())
}

var reCCNext = regexp.MustCompile(`(?s)<script[^>]+id="__NEXT_DATA__"[^>]*>(\{.*?\})</script>`)

type ccNextData struct {
	Props struct {
		PageProps struct {
			Video struct {
				ID          string  `json:"id"`
				Title       string  `json:"title"`
				Description string  `json:"description"`
				Duration    float64 `json:"duration"`
				Thumbnail   string  `json:"thumbnailUrl"`
				DownloadURL string  `json:"downloadUrl"`
				HLSURL      string  `json:"hlsUrl"`
				Creator     string  `json:"creator"`
			} `json:"video"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseNextDataHTML извлекает __NEXT_DATA__ JSON со страницы clipchamp.com/watch/<id>.
func ParseNextDataHTML(html []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reCCNext.FindSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("__NEXT_DATA__ Clipchamp не найден на %s", pageURL)
	}
	var nd ccNextData
	if err := json.Unmarshal(m[1], &nd); err != nil {
		return nil, fmt.Errorf("разбор JSON Clipchamp: %w", err)
	}
	v := nd.Props.PageProps.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Uploader:    v.Creator,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "clipchamp",
	}
	if v.DownloadURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: v.DownloadURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if v.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: v.HLSURL, ManifestURL: v.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопотоки Clipchamp %s не найдены", id)
	}
	return info, nil
}
