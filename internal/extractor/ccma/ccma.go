// Package ccma — экстрактор 3Cat / CCMA ccma.cat (1-to-1 аналог yt_dlp/extractor/ccma.py).
package ccma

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

func (e *Extractor) Name() string { return "ccma" }

func (e *Extractor) Domains() []string {
	return []string{"ccma.cat", "www.ccma.cat", "3cat.cat", "www.3cat.cat"}
}

var reCCMAID = regexp.MustCompile(`/(?:video|audio)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCCMAID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCCMAID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID CCMA из %s", u)
	}
	id := m[1]
	apiURL := "https://dinamics.ccma.cat/pvideo/media.jsp?media=video&version=0s&idint=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CCMA API: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type ccmaResp struct {
	Informacio struct {
		ID         json.Number `json:"id"`
		Title      string      `json:"titol"`
		Desc       string      `json:"descripcio"`
		DurationMS float64     `json:"durada"`
		Program    string      `json:"programa"`
	} `json:"informacio"`
	Media struct {
		URL []struct {
			File  string `json:"file"`
			Label string `json:"label"`
		} `json:"url"`
	} `json:"media"`
}

// ParseMediaJSON разбирает JSON видео 3Cat / CCMA.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp ccmaResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON CCMA: %w", err)
	}
	id := resp.Informacio.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Informacio.Title,
		Description: resp.Informacio.Desc,
		Duration:    resp.Informacio.DurationMS / 1000.0,
		Series:      resp.Informacio.Program,
		Uploader:    "CCMA / 3Cat",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ccma",
	}
	for i, u := range resp.Media.URL {
		if u.File == "" {
			continue
		}
		fid := u.Label
		if fid == "" {
			fid = fmt.Sprintf("ccma-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			Label:    u.Label,
			URL:      u.File,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки CCMA %s не найдены", id)
	}
	return info, nil
}
