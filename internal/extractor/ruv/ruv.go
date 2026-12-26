// Package ruv — экстрактор RÚV (Исландия) ruv.is (1-to-1 аналог yt_dlp/extractor/ruv.py).
package ruv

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

func (e *Extractor) Name() string { return "ruv" }

func (e *Extractor) Domains() []string {
	return []string{"ruv.is", "www.ruv.is"}
}

var reRUVID = regexp.MustCompile(`/(?:sjonvarp|utvarp)/spila/[^/]+/(\d+)/([A-Za-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRUVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRUVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID RÚV из %s", u)
	}
	apiURL := fmt.Sprintf("https://api.ruv.is/api/programs/program/%s/%s", m[1], m[2])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("RÚV API: %w", err)
	}
	return ParseProgramJSON(raw, m[2], u.String())
}

type ruvResp struct {
	Title    string `json:"title"`
	Image    string `json:"image"`
	Episodes []struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		File        string  `json:"file"`
		Subtitles   []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"subtitles"`
	} `json:"episodes"`
}

// ParseProgramJSON разбирает JSON api.ruv.is/api/programs/program/<pid>/<eid>.
func ParseProgramJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r ruvResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON RÚV: %w", err)
	}
	if len(r.Episodes) == 0 || r.Episodes[0].File == "" {
		return nil, fmt.Errorf("эпизод RÚV %s не найден", fallbackID)
	}
	ep := r.Episodes[0]
	id := ep.ID
	if id == "" {
		id = fallbackID
	}
	title := ep.Title
	if title == "" {
		title = r.Title
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Series:      r.Title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   r.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ruv",
		Formats: []model.Format{{
			ID: "hls", URL: ep.File, ManifestURL: ep.File,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}
	for _, s := range ep.Subtitles {
		if s.Value != "" {
			info.Subtitles = append(info.Subtitles, model.Subtitle{Lang: s.Name, URL: s.Value, Ext: "vtt"})
		}
	}
	return info, nil
}
