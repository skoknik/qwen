// Package parlview — экстрактор Parliament of Australia ParlView parlview.aph.gov.au (1-to-1 аналог yt_dlp/extractor/parlview.py).
package parlview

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

func (e *Extractor) Name() string { return "parlview" }

func (e *Extractor) Domains() []string {
	return []string{"parlview.aph.gov.au"}
}

var reParlPath = regexp.MustCompile(`/mediaPlayer\.php`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reParlPath.MatchString(u.Path) && u.Query().Get("videoID") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("videoID")
	if id == "" {
		id = "parlview"
	}
	apiURL := fmt.Sprintf("https://parlview.aph.gov.au/api/v3/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ParlView: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type pvVideo struct {
	Title       string  `json:"title"`
	Chamber     string  `json:"chamber"`
	Duration    float64 `json:"duration"`
	HLSURL      string  `json:"hlsUrl"`
	MP4URL      string  `json:"mp4Url"`
}

// ParseVideoJSON разбирает JSON-метаданные ParlView.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v pvVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON ParlView: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "parlview-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "parlview-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки ParlView %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "ParlView " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Chamber,
		Duration:   v.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "parlview",
		Formats:    formats,
	}, nil
}
