// Package sharepoint — экстрактор Microsoft SharePoint / Stream (1-to-1 аналог yt_dlp/extractor/sharepoint.py).
package sharepoint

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

func (e *Extractor) Name() string { return "sharepoint" }

func (e *Extractor) Domains() []string {
	return []string{"sharepoint.com", "sharepoint-df.com"}
}

var reSharePointPath = regexp.MustCompile(`/(?:sites|personal)/[^/]+/_layouts/15/stream\.aspx|/:v:/`)
var reSPItem = regexp.MustCompile(`g_fileInfo\s*=\s*(\{.*?\});`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSharePointPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка SharePoint: %w", err)
	}
	m := reSPItem.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("данные файла SharePoint не найдены на %s", u)
	}
	return ParseFileInfoJSON(m[1], u.String())
}

type spFileInfo struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Duration float64 `json:"duration"`
	Author   string  `json:"author"`
	Media    struct {
		DownloadURL string `json:"downloadUrl"`
		HLSURL      string `json:"hlsUrl"`
	} `json:"media"`
}

// ParseFileInfoJSON разбирает g_fileInfo JSON SharePoint.
func ParseFileInfoJSON(data []byte, pageURL string) (*model.VideoInfo, error) {
	var fi spFileInfo
	if err := json.Unmarshal(data, &fi); err != nil {
		return nil, fmt.Errorf("разбор JSON SharePoint: %w", err)
	}
	info := &model.VideoInfo{
		ID:         fi.ID,
		Title:      fi.Name,
		Duration:   fi.Duration,
		Uploader:   fi.Author,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "sharepoint",
	}
	if fi.Media.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      fi.Media.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if fi.Media.DownloadURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "direct",
			URL:      fi.Media.DownloadURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки SharePoint %s не найдены", fi.ID)
	}
	return info, nil
}
