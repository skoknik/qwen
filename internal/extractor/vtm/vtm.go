// Package vtm — экстрактор VTM GO vtmgo.be / vtm.be (1-to-1 аналог yt_dlp/extractor/vtm.py).
package vtm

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

func (e *Extractor) Name() string { return "vtm" }

func (e *Extractor) Domains() []string {
	return []string{"vtmgo.be", "www.vtmgo.be", "vtm.be", "www.vtm.be"}
}

var reVTMID = regexp.MustCompile(`/vtmgo/afspelen/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVTMID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVTMID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID VTM GO из %s", u)
	}
	id := m[1]
	apiURL := "https://api.vtmgo.be/v2/vtmgo/play/episodes/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("VTM GO API: %w", err)
	}
	return ParsePlayJSON(raw, id, u.String())
}

type vtmPlay struct {
	Video struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		DurationSec int    `json:"durationSeconds"`
		Streams     []struct {
			Type string `json:"type"`
			URL  string `json:"url"`
		} `json:"streams"`
	} `json:"video"`
}

// ParsePlayJSON разбирает JSON api.vtmgo.be/v2/vtmgo/play.
func ParsePlayJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p vtmPlay
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON VTM: %w", err)
	}
	v := p.Video
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    float64(v.DurationSec),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "vtm",
	}
	for i, s := range v.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		if strings.EqualFold(s.Type, "hls") || strings.Contains(s.URL, ".m3u8") {
			proto = "m3u8"
		} else if strings.EqualFold(s.Type, "dash") || strings.Contains(s.URL, ".mpd") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("vtm-%d", i),
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки VTM %s не найдены", id)
	}
	return info, nil
}
