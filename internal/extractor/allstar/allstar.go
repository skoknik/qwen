// Package allstar — экстрактор игровых клипов Allstar.gg (1-to-1 аналог yt_dlp/extractor/allstar.py).
package allstar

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

func (e *Extractor) Name() string { return "allstar" }

func (e *Extractor) Domains() []string {
	return []string{"allstar.gg", "www.allstar.gg"}
}

var reAllstarID = regexp.MustCompile(`/(?:clip|iframe)(?:\?clip=|/)([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAllstarID.MatchString(u.Path) || u.Query().Get("clip") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("clip")
	if id == "" {
		if m := reAllstarID.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID Allstar из %s", u)
	}
	apiURL := "https://api.prod.allstar.gg/clips/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Allstar API: %w", err)
	}
	return ParseClipJSON(raw, id, u.String())
}

type allstarResp struct {
	ID         string  `json:"_id"`
	Title      string  `json:"clipTitle"`
	Duration   float64 `json:"clipLength"`
	Thumbnail  string  `json:"clipImageSource"`
	ClipSource string  `json:"clipLink"`
	Username   string  `json:"username"`
}

// ParseClipJSON разбирает JSON клипа Allstar.gg.
func ParseClipJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp allstarResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Allstar: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	if resp.ClipSource == "" {
		return nil, fmt.Errorf("поток Allstar %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      resp.Title,
		Duration:   resp.Duration,
		Thumbnail:  resp.Thumbnail,
		Uploader:   resp.Username,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "allstar",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      resp.ClipSource,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
