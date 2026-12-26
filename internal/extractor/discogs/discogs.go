// Package discogs — экстрактор релизов и видео Discogs discogs.com (1-to-1 аналог yt_dlp/extractor/discogs.py).
package discogs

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

func (e *Extractor) Name() string { return "discogs" }

func (e *Extractor) Domains() []string {
	return []string{"discogs.com", "www.discogs.com"}
}

var reDiscogsID = regexp.MustCompile(`/(release|master)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDiscogsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDiscogsID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Discogs из %s", u)
	}
	kind := m[1] + "s"
	apiURL := fmt.Sprintf("https://api.discogs.com/%s/%s", kind, m[2])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Discogs API: %w", err)
	}
	return ParseReleaseJSON(raw, m[2], u.String())
}

type discogsRelease struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Artists []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Thumb  string `json:"thumb"`
	Videos []struct {
		URI         string  `json:"uri"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
	} `json:"videos"`
}

// ParseReleaseJSON разбирает JSON api.discogs.com/(releases|masters)/<id>.
func ParseReleaseJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r discogsRelease
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Discogs: %w", err)
	}
	id := fallbackID
	if r.ID > 0 {
		id = fmt.Sprintf("%d", r.ID)
	}
	artist := ""
	if len(r.Artists) > 0 {
		artist = r.Artists[0].Name
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      r.Title,
		Uploader:   artist,
		Thumbnail:  r.Thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "discogs",
	}
	for i, v := range r.Videos {
		if v.URI == "" {
			continue
		}
		if info.Duration == 0 && v.Duration > 0 {
			info.Duration = v.Duration
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("discogs-video-%d", i), URL: v.URI,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true,
			Label: v.Title, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеозаписи Discogs %s не найдены", id)
	}
	return info, nil
}
