// Package dumpert — экстрактор Dumpert (Нидерланды) dumpert.nl (1-to-1 аналог yt_dlp/extractor/dumpert.py).
package dumpert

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

func (e *Extractor) Name() string { return "dumpert" }

func (e *Extractor) Domains() []string {
	return []string{"dumpert.nl", "www.dumpert.nl", "legacy.dumpert.nl"}
}

var reDumpertID = regexp.MustCompile(`/(?:item|mediabase)/(\d+_[a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDumpertID.MatchString(u.Path) || u.Query().Get("selectedId") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("selectedId")
	if id == "" {
		if m := reDumpertID.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID Dumpert из %s", u)
	}
	apiURL := "https://api-live.dumpert.nl/mobile_api/json/info/" + id + "/"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Dumpert API: %w", err)
	}
	return ParseInfoJSON(raw, id, u.String())
}

type dumpertResp struct {
	Items []struct {
		ID          string `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Still       string `json:"still"`
		Media       []struct {
			Duration float64 `json:"duration"`
			Variants []struct {
				Version string `json:"version"`
				URI     string `json:"uri"`
			} `json:"variants"`
		} `json:"media"`
	} `json:"items"`
}

// ParseInfoJSON разбирает JSON Dumpert mobile API.
func ParseInfoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp dumpertResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Dumpert: %w", err)
	}
	if len(resp.Items) == 0 {
		return nil, fmt.Errorf("элемент Dumpert %s не найден", fallbackID)
	}
	item := resp.Items[0]
	id := item.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       item.Title,
		Description: item.Description,
		Thumbnail:   item.Still,
		Uploader:    "Dumpert",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dumpert",
	}
	for _, m := range item.Media {
		if info.Duration == 0 && m.Duration > 0 {
			info.Duration = m.Duration
		}
		for i, v := range m.Variants {
			if v.URI == "" {
				continue
			}
			fid := v.Version
			if fid == "" {
				fid = fmt.Sprintf("v-%d", i)
			}
			proto := "https"
			manifest := ""
			if v.Version == "stream" {
				proto = "m3u8"
				manifest = v.URI
			}
			info.Formats = append(info.Formats, model.Format{
				ID: fid, URL: v.URI, ManifestURL: manifest,
				Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Dumpert %s не найдены", id)
	}
	return info, nil
}
