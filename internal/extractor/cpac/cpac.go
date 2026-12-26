// Package cpac — экстрактор CPAC Canada cpac.ca (1-to-1 аналог yt_dlp/extractor/cpac.py).
package cpac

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

func (e *Extractor) Name() string { return "cpac" }

func (e *Extractor) Domains() []string {
	return []string{"cpac.ca", "www.cpac.ca"}
}

var reCPACID = regexp.MustCompile(`id=([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCPACID.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCPACID.FindStringSubmatch(u.RawQuery)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID CPAC из %s", u)
	}
	id := m[1]
	apiURL := "https://www.cpac.ca/api/1/services/contentModel.json?url=/episode&id=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CPAC API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type cpacResp struct {
	Data struct {
		Video struct {
			ID          string  `json:"id"`
			Title       string  `json:"titleEn"`
			Description string  `json:"descriptionEn"`
			Duration    float64 `json:"duration"`
			HLSURL      string  `json:"hlsUrl"`
		} `json:"video"`
	} `json:"data"`
}

// ParseEpisodeJSON разбирает JSON эпизода CPAC.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp cpacResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON CPAC: %w", err)
	}
	v := resp.Data.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток CPAC %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Uploader:    "CPAC",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cpac",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
