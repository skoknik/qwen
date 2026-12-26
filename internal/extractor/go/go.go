// Package go — экстрактор Disney/ABC GO Network (go.com / freeform / fxnetworks) (1-to-1 аналог yt_dlp/extractor/go.py).
package goext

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

func (e *Extractor) Name() string { return "go" }

func (e *Extractor) Domains() []string {
	return []string{"abc.go.com", "freeform.go.com", "fxnetworks.com", "disneynow.com"}
}

var reGoVideoID = regexp.MustCompile(`/video/(?:vdka|VDKA)(\d+)|/(?:episode|clip)/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGoVideoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "go"
	if m := reGoVideoID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = "VDKA" + m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://api.contents.watchabc.go.com/vp2/ws/contents/3000/videos/001/001/-1/-1/-1/%s/-1/-1.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Go: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type goResp struct {
	Video []struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"longdescription"`
		Duration    float64 `json:"duration"`
		Assets      struct {
			Asset []struct {
				Format string `json:"format"`
				Value  string `json:"value"`
			} `json:"asset"`
		} `json:"assets"`
	} `json:"video"`
}

// ParseVideoJSON разбирает JSON-метаданные видео ABC/Disney GO.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r goResp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Go: %w", err)
	}
	if len(r.Video) == 0 {
		return nil, fmt.Errorf("видео Go %s не найдено", id)
	}
	v := r.Video[0]
	if v.ID != "" {
		id = v.ID
	}
	var formats []model.Format
	for i, a := range v.Assets.Asset {
		if a.Value == "" {
			continue
		}
		ext := "mp4"
		proto := "https"
		if a.Format == "MOV" || regexp.MustCompile(`\.m3u8`).MatchString(a.Value) {
			ext = "m3u8"
			proto = "m3u8_native"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("go-%d", i+1),
			URL:      a.Value,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Go %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "GO " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration / 1000.0,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "go",
		Formats:     formats,
	}, nil
}
