// Package spreaker — экстрактор Spreaker spreaker.com (1-to-1 аналог yt_dlp/extractor/spreaker.py).
package spreaker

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

func (e *Extractor) Name() string { return "spreaker" }

func (e *Extractor) Domains() []string {
	return []string{"spreaker.com", "www.spreaker.com"}
}

var reSpreakerID = regexp.MustCompile(`/(?:episode|user/[^/]+)/[^/]*?(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSpreakerID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSpreakerID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Spreaker из %s", u)
	}
	id := m[1]
	apiURL := "https://api.spreaker.com/v2/episodes/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Spreaker API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type spreakerResp struct {
	Response struct {
		Episode struct {
			EpisodeID   int    `json:"episode_id"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Duration    int    `json:"duration"`
			ImageURL    string `json:"image_url"`
			PlaybackURL string `json:"playback_url"`
			DownloadURL string `json:"download_url"`
			Author      struct {
				Fullname string `json:"fullname"`
			} `json:"author"`
		} `json:"episode"`
	} `json:"response"`
}

// ParseEpisodeJSON разбирает JSON api.spreaker.com/v2/episodes/<id>.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r spreakerResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Spreaker: %w", err)
	}
	ep := r.Response.Episode
	info := &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Uploader:    ep.Author.Fullname,
		Duration:    float64(ep.Duration) / 1000,
		Thumbnail:   ep.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "spreaker",
	}
	if ep.DownloadURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "spreaker-download",
			URL:      ep.DownloadURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		})
	}
	if ep.PlaybackURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "spreaker-playback",
			URL:      ep.PlaybackURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки Spreaker %s не найдены", id)
	}
	return info, nil
}
