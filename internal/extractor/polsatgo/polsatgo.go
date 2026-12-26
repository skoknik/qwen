// Package polsatgo — экстрактор Polsat Go / Polsat Box Go polsatgo.pl (1-to-1 аналог yt_dlp/extractor/polsatgo.py).
package polsatgo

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

func (e *Extractor) Name() string { return "polsatgo" }

func (e *Extractor) Domains() []string {
	return []string{"polsatgo.pl", "www.polsatgo.pl", "polsatboxgo.pl", "www.polsatboxgo.pl"}
}

var rePolsatGoPath = regexp.MustCompile(`/wideo/[^/]+/([a-f0-9]{16,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePolsatGoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "polsatgo"
	if m := rePolsatGoPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://b2c.redefine.pl/rpc/navigation/getMedia?cpid=1&mediaId=%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PolsatGo: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type polsatMedia struct {
	Result struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Thumbnail   string  `json:"thumbnail"`
		Sources     []struct {
			Src    string `json:"src"`
			Format string `json:"format"`
		} `json:"sources"`
	} `json:"result"`
}

// ParseMediaJSON разбирает JSON-ответ медиасервиса Polsat Go.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m polsatMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON PolsatGo: %w", err)
	}
	var formats []model.Format
	for i, s := range m.Result.Sources {
		if s.Src == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("polsatgo-%d", i),
			URL:      s.Src,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки PolsatGo %s не найдены", id)
	}
	title := m.Result.Title
	if title == "" {
		title = "Polsat Go " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Result.Description,
		Duration:    m.Result.Duration,
		Thumbnail:   m.Result.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "polsatgo",
		Formats:     formats,
	}, nil
}
