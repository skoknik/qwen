// Package radiofrance — экстрактор Radio France radiofrance.fr (1-to-1 аналог yt_dlp/extractor/radiofrance.py).
package radiofrance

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

func (e *Extractor) Name() string { return "radiofrance" }

func (e *Extractor) Domains() []string {
	return []string{"radiofrance.fr", "www.radiofrance.fr", "franceinter.fr", "franceculture.fr", "francemusique.fr", "fip.fr", "mouv.fr"}
}

var reRFPath = regexp.MustCompile(`^/(?:franceinter|franceculture|francemusique|franceinfo|fip|mouv)/podcasts/[^/?#]+/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRFPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRFPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Radio France из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Radio France HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var reRFLD = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"(?:AudioObject|RadioEpisode)".*?\})</script>`)

type rfLD struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ContentURL  string `json:"contentUrl"`
	Audio       struct {
		ContentURL string `json:"contentUrl"`
	} `json:"audio"`
}

// ParsePageHTML извлекает AudioObject / RadioEpisode JSON-LD со страницы Radio France.
func ParsePageHTML(html []byte, slug, pageURL string) (*model.VideoInfo, error) {
	m := reRFLD.FindSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("JSON-LD Radio France не найден на %s", pageURL)
	}
	var ld rfLD
	if err := json.Unmarshal(m[1], &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD Radio France: %w", err)
	}
	audioURL := ld.ContentURL
	if audioURL == "" {
		audioURL = ld.Audio.ContentURL
	}
	if audioURL == "" {
		return nil, fmt.Errorf("аудиопоток Radio France %s не найден", slug)
	}
	return &model.VideoInfo{
		ID:          slug,
		Title:       ld.Name,
		Description: ld.Description,
		Uploader:    "Radio France",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "radiofrance",
		Formats: []model.Format{{
			ID: "mp3", URL: audioURL,
			Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 192,
		}},
	}, nil
}
