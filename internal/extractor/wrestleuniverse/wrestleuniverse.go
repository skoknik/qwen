// Package wrestleuniverse — экстрактор WRESTLE UNIVERSE (Япония) wrestle-universe.com (1-to-1 аналог yt_dlp/extractor/wrestleuniverse.py).
package wrestleuniverse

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

func (e *Extractor) Name() string { return "wrestleuniverse" }

func (e *Extractor) Domains() []string {
	return []string{"wrestle-universe.com", "www.wrestle-universe.com"}
}

var reWUPath = regexp.MustCompile(`/(?:en|ja)?/?(?:videos|lives)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWUPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "wrestleuniverse"
	if m := reWUPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.wrestle-universe.com/v1/videoEpisodes/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("WrestleUniverse: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type wuEpisode struct {
	DisplayName string  `json:"displayName"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные WRESTLE UNIVERSE.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v wuEpisode
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON WrestleUniverse: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("потоки WrestleUniverse %s не найдены", id)
	}
	title := v.DisplayName
	if title == "" {
		title = "WRESTLE UNIVERSE " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "wrestleuniverse",
		Formats: []model.Format{
			{
				ID:       "wu-hls",
				URL:      v.HLSURL,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}
