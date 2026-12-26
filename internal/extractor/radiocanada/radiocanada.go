// Package radiocanada — экстрактор Radio-Canada / ICI TOU.TV (Канада) radio-canada.ca (1-to-1 аналог yt_dlp/extractor/radiocanada.py).
package radiocanada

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

func (e *Extractor) Name() string { return "radiocanada" }

func (e *Extractor) Domains() []string {
	return []string{"ici.radio-canada.ca", "radio-canada.ca", "ici.tou.tv", "ohdio.radio-canada.ca"}
}

var reRadioCanadaID = regexp.MustCompile(`/(?:media|tele|ohdio|emissions)/[^/]*?(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRadioCanadaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRadioCanadaID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Radio-Canada из %s", u)
	}
	apiURL := "https://services.radio-canada.ca/media/validation/v2/?appCode=medianet&output=json&idMedia=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Radio-Canada API: %w", err)
	}
	return ParseValidationJSON(raw, m[1], u.String())
}

type rcValidation struct {
	ID          string  `json:"idMedia"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	URL         string  `json:"url"`
	Params      []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"params"`
}

// ParseValidationJSON разбирает JSON services.radio-canada.ca/media/validation/v2.
func ParseValidationJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v rcValidation
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Radio-Canada: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	title := v.Title
	if title == "" {
		title = "Radio-Canada " + id
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		Uploader:    "Radio-Canada",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "radiocanada",
	}
	if v.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: v.URL, ManifestURL: v.URL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Radio-Canada %s не найдены", id)
	}
	return info, nil
}
