// Package dailywire — экстрактор The Daily Wire dailywire.com (1-to-1 аналог yt_dlp/extractor/dailywire.py).
package dailywire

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

func (e *Extractor) Name() string { return "dailywire" }

func (e *Extractor) Domains() []string {
	return []string{"dailywire.com", "www.dailywire.com"}
}

var reDWPath = regexp.MustCompile(`^/(?:episode|videos|podcasts|watch)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDWPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDWPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Daily Wire из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Daily Wire HTML: %w", err)
	}
	return ParseNextDataHTML(body, m[1], u.String())
}

var reDWNext = regexp.MustCompile(`(?s)<script[^>]+id="__NEXT_DATA__"[^>]*>(\{.*?\})</script>`)

type dwNextData struct {
	Props struct {
		PageProps struct {
			Episode struct {
				ID          string  `json:"id"`
				Title       string  `json:"title"`
				Description string  `json:"description"`
				Duration    float64 `json:"duration"`
				Thumbnail   string  `json:"thumbnail"`
				VideoURL    string  `json:"videoUrl"`
				AudioURL    string  `json:"audioUrl"`
			} `json:"episode"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseNextDataHTML извлекает __NEXT_DATA__ JSON со страницы Daily Wire.
func ParseNextDataHTML(html []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reDWNext.FindSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("__NEXT_DATA__ Daily Wire не найден на %s", pageURL)
	}
	var nd dwNextData
	if err := json.Unmarshal(m[1], &nd); err != nil {
		return nil, fmt.Errorf("разбор __NEXT_DATA__ Daily Wire: %w", err)
	}
	ep := nd.Props.PageProps.Episode
	id := ep.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dailywire",
	}
	if ep.VideoURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls-video", URL: ep.VideoURL, ManifestURL: ep.VideoURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if ep.AudioURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "audio-mp3", URL: ep.AudioURL,
			Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 192,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Daily Wire %s не найдены", id)
	}
	return info, nil
}
