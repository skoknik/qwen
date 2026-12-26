// Package telemundo — экстрактор Telemundo telemundo.com (1-to-1 аналог yt_dlp/extractor/telemundo.py).
package telemundo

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

func (e *Extractor) Name() string { return "telemundo" }

func (e *Extractor) Domains() []string {
	return []string{"telemundo.com", "www.telemundo.com"}
}

var reTelemundoID = regexp.MustCompile(`/(?:videos|shows|noticias)/[^/]+/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTelemundoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTelemundoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Telemundo из %s", u)
	}
	slug := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Telemundo page: %w", err)
	}
	return ParsePageHTML(htmlDoc, slug, u.String())
}

var reTelemundoMeta = regexp.MustCompile(`drupal-settings-json">(\{.*?\})</script>`)

type telemundoSettings struct {
	Video struct {
		ID          string  `json:"mpxId"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		ShowName    string  `json:"showName"`
		Thumbnail   string  `json:"thumbnail"`
		MediaURL    string  `json:"mediaUrl"`
	} `json:"video"`
}

// ParsePageHTML разбирает настройки drupal-settings-json страницы Telemundo.
func ParsePageHTML(htmlDoc, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reTelemundoMeta.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("метаданные Telemundo %s не найдены", fallbackID)
	}
	var st telemundoSettings
	if err := json.Unmarshal([]byte(m[1]), &st); err != nil {
		return nil, fmt.Errorf("разбор JSON Telemundo: %w", err)
	}
	if st.Video.MediaURL == "" {
		return nil, fmt.Errorf("поток Telemundo %s не найден", fallbackID)
	}
	id := st.Video.ID
	if id == "" {
		id = fallbackID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       st.Video.Title,
		Description: st.Video.Description,
		Series:      st.Video.ShowName,
		Duration:    st.Video.Duration,
		Thumbnail:   st.Video.Thumbnail,
		Uploader:    "Telemundo",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "telemundo",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      st.Video.MediaURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
