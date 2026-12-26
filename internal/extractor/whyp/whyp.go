// Package whyp — экстрактор Whyp whyp.it (1-to-1 аналог yt_dlp/extractor/whyp.py).
package whyp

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

func (e *Extractor) Name() string { return "whyp" }

func (e *Extractor) Domains() []string {
	return []string{"whyp.it", "www.whyp.it"}
}

var reWhypID = regexp.MustCompile(`/tracks/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWhypID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWhypID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Whyp из %s", u)
	}
	id := m[1]
	apiURL := "https://api.whyp.it/api/tracks/" + id
	if token := u.Query().Get("token"); token != "" {
		apiURL += "?token=" + url.QueryEscape(token)
	}
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Whyp API: %w", err)
	}
	return ParseTrackJSON(raw, id, u.String())
}

type whypResp struct {
	Track struct {
		ID           json.Number `json:"id"`
		Title        string      `json:"title"`
		Description  string      `json:"description"`
		Duration     float64     `json:"duration"`
		LossyURL     string      `json:"lossy_url"`
		LosslessURL  string      `json:"lossless_url"`
		ArtworkURL   string      `json:"artwork_url"`
		User         struct {
			Username string `json:"username"`
		} `json:"user"`
	} `json:"track"`
}

// ParseTrackJSON разбирает ответ api.whyp.it/api/tracks/<id>.
func ParseTrackJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp whypResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Whyp: %w", err)
	}
	tr := resp.Track
	id := tr.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       tr.Title,
		Description: tr.Description,
		Uploader:    tr.User.Username,
		Duration:    tr.Duration,
		Thumbnail:   tr.ArtworkURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "whyp",
	}
	if tr.LossyURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "lossy",
			URL:      tr.LossyURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		})
	}
	if tr.LosslessURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "lossless",
			URL:      tr.LosslessURL,
			Ext:      "flac",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Whyp %s не найдены", id)
	}
	return info, nil
}
