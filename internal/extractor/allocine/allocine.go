// Package allocine — экстрактор AlloCiné allocine.fr (1-to-1 аналог yt_dlp/extractor/allocine.py).
package allocine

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

func (e *Extractor) Name() string { return "allocine" }

func (e *Extractor) Domains() []string {
	return []string{"allocine.fr", "www.allocine.fr"}
}

var reAlloCineID = regexp.MustCompile(`/video/player_gen_cmedia=(\d+)`)
var reAlloCineModel = regexp.MustCompile(`data-model=["'](\{[^"']+\})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAlloCineID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAlloCineID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID AlloCiné из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка AlloCiné: %w", err)
	}
	dm := reAlloCineModel.FindSubmatch(page)
	if dm == nil {
		return nil, fmt.Errorf("данные видео AlloCiné %s не найдены", m[1])
	}
	return ParseModelJSON(dm[1], m[1], u.String())
}

type allocineModel struct {
	Videos []struct {
		ID       json.Number       `json:"id"`
		Title    string            `json:"title"`
		Duration float64           `json:"duration"`
		Sources  map[string]string `json:"sources"`
	} `json:"videos"`
}

// ParseModelJSON разбирает data-model JSON AlloCiné.
func ParseModelJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var mdl allocineModel
	if err := json.Unmarshal(data, &mdl); err != nil {
		return nil, fmt.Errorf("разбор JSON AlloCiné: %w", err)
	}
	if len(mdl.Videos) == 0 {
		return nil, fmt.Errorf("видео AlloCiné %s не найдены", fallbackID)
	}
	v := mdl.Videos[0]
	id := v.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Duration:   v.Duration,
		Uploader:   "AlloCiné",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "allocine",
	}
	for q, src := range v.Sources {
		if src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       q,
			Label:    q,
			URL:      src,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки AlloCiné %s не найдены", id)
	}
	return info, nil
}
