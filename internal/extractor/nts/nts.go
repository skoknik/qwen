// Package nts — экстрактор NTS Radio nts.live (1-to-1 аналог yt_dlp/extractor/nts.py).
package nts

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

func (e *Extractor) Name() string { return "nts" }

func (e *Extractor) Domains() []string {
	return []string{"nts.live", "www.nts.live"}
}

var reNTSPath = regexp.MustCompile(`/shows/([^/]+)/episodes/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNTSPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNTSPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь show/episode NTS из %s", u)
	}
	id := m[2]
	apiURL := "https://www.nts.live/api/v2/shows/" + url.PathEscape(m[1]) + "/episodes/" + url.PathEscape(m[2])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NTS Radio API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type ntsEpisode struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	AudioSources []struct {
		URL    string `json:"url"`
		Source string `json:"source"`
	} `json:"audio_sources"`
	Media struct {
		PictureLarge string `json:"picture_large"`
	} `json:"media"`
}

// ParseEpisodeJSON разбирает JSON выпуска NTS Radio.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var ep ntsEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON NTS: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ep.Name,
		Description: ep.Description,
		Thumbnail:   ep.Media.PictureLarge,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nts",
	}
	for i, src := range ep.AudioSources {
		if src.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("nts-%s-%d", src.Source, i),
			URL:      src.URL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиоисточники NTS %s не найдены", id)
	}
	return info, nil
}
