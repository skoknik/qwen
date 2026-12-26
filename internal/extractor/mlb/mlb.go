// Package mlb — экстрактор MLB mlb.com/video (1-to-1 аналог yt_dlp/extractor/mlb.py).
package mlb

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

func (e *Extractor) Name() string { return "mlb" }

func (e *Extractor) Domains() []string {
	return []string{"mlb.com", "www.mlb.com"}
}

var reMLBSlug = regexp.MustCompile(`/video/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMLBSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMLBSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug MLB из %s", u)
	}
	slug := m[1]
	apiURL := "https://www.mlb.com/data-service/en/videos/" + url.PathEscape(slug)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("MLB data-service: %w", err)
	}
	return ParseVideoJSON(raw, slug, u.String())
}

type mlbVideo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    string `json:"duration"`
	Feeds       []struct {
		Playbacks []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"playbacks"`
	} `json:"feeds"`
}

// ParseVideoJSON разбирает JSON mlb.com/data-service/en/videos/<slug>.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v mlbVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON MLB: %w", err)
	}
	if v.ID != "" {
		id = v.ID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mlb",
	}
	for _, feed := range v.Feeds {
		for i, pb := range feed.Playbacks {
			if pb.URL == "" {
				continue
			}
			proto := "https"
			if strings.Contains(pb.URL, ".m3u8") || strings.Contains(strings.ToLower(pb.Name), "hls") {
				proto = "m3u8"
			}
			fid := pb.Name
			if fid == "" {
				fid = fmt.Sprintf("mlb-%d", i)
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       fid,
				URL:      pb.URL,
				Ext:      "mp4",
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки MLB %s не найдены", id)
	}
	return info, nil
}
