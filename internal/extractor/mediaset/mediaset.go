// Package mediaset — экстрактор Mediaset Infinity mediasetinfinity.mediaset.it (1-to-1 аналог yt_dlp/extractor/mediaset.py).
package mediaset

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "mediaset" }

func (e *Extractor) Domains() []string {
	return []string{"mediasetinfinity.mediaset.it", "mediasetplay.mediaset.it", "mediaset.it"}
}

var reMediasetID = regexp.MustCompile(`_(F[0-9A-Z]+)$|/(F[0-9A-Z]{10,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMediasetID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := ""
	if m := reMediasetID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID Mediaset из %s", u)
	}
	apiURL := "https://feed.entertainment.tv.theplatform.eu/f/PR1GhC/mediaset-prod-all-programs-v2?byGuid=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Mediaset feed API: %w", err)
	}
	return ParseFeedJSON(raw, id, u.String())
}

type mediasetFeed struct {
	Entries []struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Media       []struct {
			PublicURL string  `json:"publicUrl"`
			Duration  float64 `json:"duration"`
		} `json:"media"`
	} `json:"entries"`
}

// ParseFeedJSON разбирает JSON-ленту Mediaset Infinity.
func ParseFeedJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var f mediasetFeed
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("разбор JSON Mediaset: %w", err)
	}
	if len(f.Entries) == 0 {
		return nil, fmt.Errorf("запись Mediaset %s не найдена", id)
	}
	e := f.Entries[0]
	info := &model.VideoInfo{
		ID:          id,
		Title:       e.Title,
		Description: e.Description,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mediaset",
	}
	for i, m := range e.Media {
		if m.PublicURL == "" {
			continue
		}
		if info.Duration == 0 && m.Duration > 0 {
			info.Duration = m.Duration
		}
		proto := "https"
		if strings.Contains(m.PublicURL, ".m3u8") {
			proto = "m3u8"
		} else if strings.Contains(m.PublicURL, ".mpd") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mediaset-%d", i),
			URL:      m.PublicURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Mediaset %s не найдены", id)
	}
	return info, nil
}
