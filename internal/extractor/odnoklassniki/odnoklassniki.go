// Package odnoklassniki — экстрактор OK.ru / Одноклассники (1-to-1 аналог yt_dlp/extractor/odnoklassniki.py).
package odnoklassniki

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "odnoklassniki" }

func (e *Extractor) Domains() []string {
	return []string{"ok.ru", "odnoklassniki.ru", "m.ok.ru"}
}

var (
	reVideoID     = regexp.MustCompile(`/(?:video|videoembed|live)/(\d+)`)
	reDataOptions = regexp.MustCompile(`data-options="([^"]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVideoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVideoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID видео Одноклассники из %s", u)
	}
	id := m[1]
	raw, err := opts.Client.GetContext(ctx, "https://ok.ru/videoembed/"+id, map[string]string{
		"Referer": "https://ok.ru/",
	})
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы OK.ru: %w", err)
	}
	return ParseHTML(string(raw), id)
}

type okOptions struct {
	Flashvars struct {
		Metadata string `json:"metadata"`
	} `json:"flashvars"`
}

type okMetadata struct {
	Movie struct {
		ID       string  `json:"id"`
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Poster   string  `json:"poster"`
	} `json:"movie"`
	Author struct {
		Name string `json:"name"`
	} `json:"author"`
	Videos []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"videos"`
	HLSManifestURL string `json:"hlsManifestUrl"`
}

// ParseHTML извлекает flashvars.metadata из data-options embed-страницы OK.ru.
func ParseHTML(body, fallbackID string) (*model.VideoInfo, error) {
	m := reDataOptions.FindStringSubmatch(body)
	if m == nil {
		return nil, fmt.Errorf("атрибут data-options не найден на странице OK.ru")
	}
	unescaped := html.UnescapeString(m[1])
	var opts okOptions
	if err := json.Unmarshal([]byte(unescaped), &opts); err != nil {
		return nil, fmt.Errorf("разбор data-options OK.ru: %w", err)
	}
	var meta okMetadata
	if err := json.Unmarshal([]byte(opts.Flashvars.Metadata), &meta); err != nil {
		return nil, fmt.Errorf("разбор flashvars.metadata OK.ru: %w", err)
	}

	id := meta.Movie.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      meta.Movie.Title,
		Duration:   meta.Movie.Duration,
		Thumbnail:  meta.Movie.Poster,
		Uploader:   meta.Author.Name,
		URL:        "https://ok.ru/video/" + id,
		WebpageURL: "https://ok.ru/video/" + id,
		Extractor:  "odnoklassniki",
	}

	qualityHeight := map[string]int{
		"mobile": 144, "lowest": 240, "low": 360,
		"sd": 480, "hd": 720, "full": 1080, "quad": 1440, "ultra": 2160,
	}

	for _, v := range meta.Videos {
		if v.URL == "" {
			continue
		}
		h := qualityHeight[strings.ToLower(v.Name)]
		info.Formats = append(info.Formats, model.Format{
			ID:       v.Name,
			URL:      v.URL,
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			Height:   h,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h + 100,
			Label:    v.Name,
		})
	}
	if meta.HLSManifestURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:          "hls",
			URL:         meta.HLSManifestURL,
			ManifestURL: meta.HLSManifestURL,
			Ext:         "mp4",
			Protocol:    "m3u8",
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10500,
			Label:       "HLS",
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопотоки OK.ru не найдены")
	}
	return info, nil
}
