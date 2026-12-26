// Package magellantv — экстрактор MagellanTV magellantv.com (1-to-1 аналог yt_dlp/extractor/magellantv.py).
package magellantv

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

func (e *Extractor) Name() string { return "magellantv" }

func (e *Extractor) Domains() []string {
	return []string{"magellantv.com", "www.magellantv.com"}
}

var (
	reMagellanPath = regexp.MustCompile(`/(?:watch|video)/([^/?#]+)`)
	reMagellanNext = regexp.MustCompile(`(?s)<script id="__NEXT_DATA__"[^>]*>(\{.*?\})</script>`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMagellanPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMagellanPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug MagellanTV из %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("MagellanTV HTML: %w", err)
	}
	nm := reMagellanNext.FindSubmatch(raw)
	if nm == nil {
		return nil, fmt.Errorf("__NEXT_DATA__ MagellanTV не найден на %s", u)
	}
	return ParseNextDataJSON(nm[1], m[1], u.String())
}

type magellanNext struct {
	Props struct {
		PageProps struct {
			ReactContext struct {
				Video struct {
					ID            string  `json:"id"`
					Title         string  `json:"title"`
					Description   string  `json:"description"`
					Duration      float64 `json:"duration"`
					ImageURL      string  `json:"imageUrl"`
					JWPURL        string  `json:"jwpUrl"`
					ManifestURL   string  `json:"manifestUrl"`
				} `json:"video"`
			} `json:"reactContext"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseNextDataJSON разбирает JSON __NEXT_DATA__ MagellanTV.
func ParseNextDataJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var nd magellanNext
	if err := json.Unmarshal(data, &nd); err != nil {
		return nil, fmt.Errorf("разбор JSON MagellanTV: %w", err)
	}
	v := nd.Props.PageProps.ReactContext.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.ImageURL,
		Uploader:    "MagellanTV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "magellantv",
	}
	hls := v.ManifestURL
	if hls == "" {
		hls = v.JWPURL
	}
	if hls != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: hls, ManifestURL: hls,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки MagellanTV %s не найдены", id)
	}
	return info, nil
}
