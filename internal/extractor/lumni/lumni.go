// Package lumni — экстрактор Lumni (Франция, France Télévisions Éducation) lumni.fr (1-to-1 аналог yt_dlp/extractor/lumni.py).
package lumni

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

func (e *Extractor) Name() string { return "lumni" }

func (e *Extractor) Domains() []string {
	return []string{"lumni.fr", "www.lumni.fr", "enseignants.lumni.fr"}
}

var (
	reLumniPath = regexp.MustCompile(`/(?:video|dossier)/[^/]+`)
	reLumniID   = regexp.MustCompile(`data-factoryid="([a-f0-9-]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLumniPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	rawHTML, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Lumni HTML: %w", err)
	}
	m := reLumniID.FindSubmatch(rawHTML)
	if m == nil {
		return nil, fmt.Errorf("factory ID Lumni не найден на %s", u)
	}
	apiURL := "https://player.webservices.francetelevisions.fr/v1/videos/" + string(m[1]) + "?device_type=desktop&browser=chrome"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Lumni FranceTV API: %w", err)
	}
	return ParseVideoJSON(raw, string(m[1]), u.String())
}

type lumniVideo struct {
	Video struct {
		URL    string `json:"url"`
		Format string `json:"format"`
	} `json:"video"`
	Meta struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		ImageURL    string  `json:"image_url"`
	} `json:"meta"`
}

// ParseVideoJSON разбирает JSON FranceTV player API для Lumni.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v lumniVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Lumni: %w", err)
	}
	id := v.Meta.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Meta.Title,
		Description: v.Meta.Description,
		Duration:    v.Meta.Duration,
		Thumbnail:   v.Meta.ImageURL,
		Uploader:    "Lumni",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "lumni",
	}
	if v.Video.URL != "" {
		proto := "m3u8"
		if v.Video.Format == "dash" {
			proto = "http_dash_segments"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: "stream", URL: v.Video.URL, ManifestURL: v.Video.URL,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("поток Lumni %s не найден", id)
	}
	return info, nil
}
