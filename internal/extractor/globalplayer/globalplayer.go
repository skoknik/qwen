// Package globalplayer — экстрактор Global Player (UK радио/подкасты: LBC, Capital, Classic FM) globalplayer.com (1-to-1 аналог yt_dlp/extractor/globalplayer.py).
package globalplayer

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

func (e *Extractor) Name() string { return "globalplayer" }

func (e *Extractor) Domains() []string {
	return []string{"globalplayer.com", "www.globalplayer.com"}
}

var reGPPath = regexp.MustCompile(`/(?:podcasts|catchup|live)/([a-zA-Z0-9_/-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGPPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "globalplayer"
	if m := reGPPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("GlobalPlayer: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reGPNext = regexp.MustCompile(`(?s)<script[^>]+id="__NEXT_DATA__"[^>]*>(\{.*?\})</script>`)

type gpNext struct {
	Props struct {
		PageProps struct {
			Episode struct {
				Title       string  `json:"title"`
				Description string  `json:"description"`
				Duration    float64 `json:"duration"`
				ImageURL    string  `json:"imageUrl"`
				StreamURL   string  `json:"streamUrl"`
			} `json:"episode"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParsePageHTML разбирает __NEXT_DATA__ страницы Global Player.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reGPNext.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("данные GlobalPlayer %s не найдены", id)
	}
	var payload gpNext
	if err := json.Unmarshal([]byte(m[1]), &payload); err != nil {
		return nil, fmt.Errorf("разбор JSON GlobalPlayer: %w", err)
	}
	ep := payload.Props.PageProps.Episode
	if ep.StreamURL == "" {
		return nil, fmt.Errorf("аудиопоток GlobalPlayer %s не найден", id)
	}
	title := ep.Title
	if title == "" {
		title = "Global Player " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "globalplayer",
		Formats: []model.Format{{
			ID:       "gp-audio",
			URL:      ep.StreamURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}
