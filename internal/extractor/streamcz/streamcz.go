// Package streamcz — экстрактор Stream.cz / Seznam Televize (Чехия) stream.cz (1-to-1 аналог yt_dlp/extractor/streamcz.py).
package streamcz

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

func (e *Extractor) Name() string { return "streamcz" }

func (e *Extractor) Domains() []string {
	return []string{"stream.cz", "www.stream.cz", "televizeseznam.cz", "www.televizeseznam.cz"}
}

var reStreamCZID = regexp.MustCompile(`-(\d+)(?:$|[/?#])`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reStreamCZID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reStreamCZID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Stream.cz из %s", u)
	}
	apiURL := "https://www.stream.cz/API/episode/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Stream.cz API: %w", err)
	}
	return ParseEpisodeJSON(raw, m[1], u.String())
}

type streamCZEpisode struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"web_site_text"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	VideoQualities []struct {
		QualityLabel string `json:"quality_label"`
		Formats      []struct {
			Source  string `json:"source"`
			Type    string `json:"type"`
			Quality string `json:"quality"`
		} `json:"formats"`
	} `json:"video_qualities"`
}

// ParseEpisodeJSON разбирает JSON эпизода Stream.cz API.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var ep streamCZEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Stream.cz: %w", err)
	}
	id := fallbackID
	if ep.ID > 0 {
		id = fmt.Sprintf("%d", ep.ID)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ep.Name,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.Image,
		Uploader:    "Stream.cz",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "streamcz",
	}
	for i, q := range ep.VideoQualities {
		for j, f := range q.Formats {
			if f.Source == "" {
				continue
			}
			fid := f.Quality
			if fid == "" {
				fid = fmt.Sprintf("%s-%d-%d", q.QualityLabel, i, j)
			}
			info.Formats = append(info.Formats, model.Format{
				ID: fid, URL: f.Source,
				Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Stream.cz %s не найдены", id)
	}
	return info, nil
}
