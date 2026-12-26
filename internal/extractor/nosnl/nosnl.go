// Package nosnl — экстрактор NOS.nl nos.nl/video & nos.nl/artikel (1-to-1 аналог yt_dlp/extractor/nosnl.py).
package nosnl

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

func (e *Extractor) Name() string { return "nosnl" }

func (e *Extractor) Domains() []string {
	return []string{"nos.nl", "www.nos.nl"}
}

var reNOSID = regexp.MustCompile(`/(?:video|artikel|uitzending|collectie)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNOSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNOSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID NOS.nl из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("NOS.nl webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var reNOSNextData = regexp.MustCompile(`(?s)<script[^>]+id=["']__NEXT_DATA__["'][^>]*>(\{.*?\})</script>`)

type nosNextData struct {
	Props struct {
		PageProps struct {
			Data struct {
				Title       string `json:"title"`
				Description string `json:"description"`
				Duration    int    `json:"duration"`
				StreamURL   string `json:"streamUrl"`
				Formats     []struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"formats"`
			} `json:"data"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseWebpage разбирает __NEXT_DATA__ страницы nos.nl.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nosnl",
	}
	if m := reNOSNextData.FindStringSubmatch(htmlDoc); m != nil {
		var nd nosNextData
		if err := json.Unmarshal([]byte(m[1]), &nd); err == nil {
			d := nd.Props.PageProps.Data
			if d.Title != "" {
				info.Title = d.Title
			}
			if d.Description != "" {
				info.Description = d.Description
			}
			if d.Duration > 0 {
				info.Duration = d.Duration
			}
			if d.StreamURL != "" {
				proto := "https"
				if strings.Contains(d.StreamURL, ".m3u8") {
					proto = "m3u8"
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       "nos-stream",
					URL:      d.StreamURL,
					Ext:      "mp4",
					Protocol: proto,
					HasVideo: true,
					HasAudio: true,
					Quality:  11080,
				})
			}
			for i, f := range d.Formats {
				if f.URL == "" {
					continue
				}
				proto := "https"
				if strings.Contains(f.URL, ".m3u8") {
					proto = "m3u8"
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       fmt.Sprintf("nos-%s-%d", f.Name, i),
					URL:      f.URL,
					Ext:      "mp4",
					Protocol: proto,
					HasVideo: true,
					HasAudio: true,
					Quality:  10720,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки NOS.nl %s не найдены", id)
	}
	return info, nil
}
