// Package wikimedia — экстрактор Wikimedia Commons commons.wikimedia.org (1-to-1 аналог yt_dlp/extractor/wikimedia.py).
package wikimedia

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "wikimedia" }

func (e *Extractor) Domains() []string {
	return []string{"commons.wikimedia.org", "upload.wikimedia.org"}
}

var reWikiFile = regexp.MustCompile(`/wiki/File:([^?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWikiFile.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWikiFile.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь имя файла Wikimedia из %s", u)
	}
	title := "File:" + m[1]
	apiURL := "https://commons.wikimedia.org/w/api.php?action=query&format=json&prop=videoinfo&viprop=url|size|mime|derivatives|user&titles=" + url.QueryEscape(title)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Wikimedia API: %w", err)
	}
	return ParseAPIJSON(raw, m[1], u.String())
}

type wikiAPI struct {
	Query struct {
		Pages map[string]struct {
			Title     string `json:"title"`
			VideoInfo []struct {
				URL         string  `json:"url"`
				User        string  `json:"user"`
				Duration    float64 `json:"duration"`
				Width       int     `json:"width"`
				Height      int     `json:"height"`
				Derivatives []struct {
					Src      string `json:"src"`
					ShortHdr string `json:"shorttitle"`
					Width    int    `json:"width"`
					Height   int    `json:"height"`
				} `json:"derivatives"`
			} `json:"videoinfo"`
		} `json:"pages"`
	} `json:"query"`
}

// ParseAPIJSON разбирает ответ MediaWiki action=query&prop=videoinfo.
func ParseAPIJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r wikiAPI
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Wikimedia: %w", err)
	}
	for _, pg := range r.Query.Pages {
		if len(pg.VideoInfo) == 0 {
			continue
		}
		vi := pg.VideoInfo[0]
		title := strings.TrimPrefix(pg.Title, "File:")
		if title == "" {
			title = fallbackID
		}
		info := &model.VideoInfo{
			ID:         fallbackID,
			Title:      title,
			Uploader:   vi.User,
			Duration:   vi.Duration,
			URL:        pageURL,
			WebpageURL: pageURL,
			Extractor:  "wikimedia",
		}
		if vi.URL != "" {
			ext := strings.TrimPrefix(path.Ext(vi.URL), ".")
			if ext == "" {
				ext = "webm"
			}
			info.Formats = append(info.Formats, model.Format{
				ID: "original", URL: vi.URL, Ext: ext,
				Protocol: "https", Width: vi.Width, Height: vi.Height, HasVideo: true, HasAudio: true,
				Quality: 10000 + vi.Height + 50,
			})
		}
		for i, d := range vi.Derivatives {
			if d.Src == "" {
				continue
			}
			ext := strings.TrimPrefix(path.Ext(d.Src), ".")
			if ext == "" {
				ext = "webm"
			}
			info.Formats = append(info.Formats, model.Format{
				ID: fmt.Sprintf("deriv-%d", i), URL: d.Src, Ext: ext,
				Protocol: "https", Width: d.Width, Height: d.Height, HasVideo: true, HasAudio: true,
				Label: d.ShortHdr, Quality: 10000 + d.Height,
			})
		}
		if len(info.Formats) > 0 {
			return info, nil
		}
	}
	return nil, fmt.Errorf("медиафайлы Wikimedia %s не найдены", fallbackID)
}
