// Package snapchat — экстрактор Snapchat Spotlight / Stories snapchat.com (1-to-1 аналог yt_dlp/extractor/snapchat.py).
package snapchat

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

func (e *Extractor) Name() string { return "snapchat" }

func (e *Extractor) Domains() []string {
	return []string{"snapchat.com", "www.snapchat.com", "story.snapchat.com", "t.snapchat.com"}
}

var reSnapchatPath = regexp.MustCompile(`/(?:spotlight|add|s|p)/([a-zA-Z0-9._-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSnapchatPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSnapchatPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Snapchat из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Snapchat page: %w", err)
	}
	return ParseNextDataHTML(htmlDoc, id, u.String())
}

var reSnapNextData = regexp.MustCompile(`<script[^>]+id=["']__NEXT_DATA__["'][^>]*>(\{.*?\})</script>`)

type snapNextData struct {
	Props struct {
		PageProps struct {
			Story struct {
				Metadata struct {
					Title string `json:"title"`
				} `json:"storyTitle"`
				SnapList []struct {
					SnapID struct {
						Value string `json:"value"`
					} `json:"snapId"`
					SnapURLs struct {
						MediaURL        string `json:"mediaUrl"`
						MediaPreviewURL struct {
							Value string `json:"value"`
						} `json:"mediaPreviewUrl"`
					} `json:"snapUrls"`
				} `json:"snapList"`
			} `json:"story"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseNextDataHTML разбирает __NEXT_DATA__ страниц Snapchat Spotlight/Stories.
func ParseNextDataHTML(htmlDoc, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reSnapNextData.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("__NEXT_DATA__ Snapchat %s не найден", fallbackID)
	}
	var nd snapNextData
	if err := json.Unmarshal([]byte(m[1]), &nd); err != nil {
		return nil, fmt.Errorf("разбор JSON Snapchat: %w", err)
	}
	snaps := nd.Props.PageProps.Story.SnapList
	title := nd.Props.PageProps.Story.Metadata.Title
	if title == "" {
		title = extractor.OGSearchTitle(htmlDoc)
	}
	if title == "" {
		title = "Snapchat " + fallbackID
	}
	info := &model.VideoInfo{
		ID:         fallbackID,
		Title:      title,
		Uploader:   "Snapchat",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "snapchat",
	}
	for i, s := range snaps {
		if s.SnapURLs.MediaURL == "" {
			continue
		}
		if info.Thumbnail == "" && s.SnapURLs.MediaPreviewURL.Value != "" {
			info.Thumbnail = s.SnapURLs.MediaPreviewURL.Value
		}
		fid := s.SnapID.Value
		if fid == "" {
			fid = fmt.Sprintf("snap-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      s.SnapURLs.MediaURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("медиапотоки Snapchat %s не найдены", fallbackID)
	}
	return info, nil
}
