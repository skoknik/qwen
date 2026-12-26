// Package clyp — экстрактор Clyp clyp.it (1-to-1 аналог yt_dlp/extractor/clyp.py).
package clyp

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

func (e *Extractor) Name() string { return "clyp" }

func (e *Extractor) Domains() []string {
	return []string{"clyp.it", "www.clyp.it"}
}

var reClypID = regexp.MustCompile(`^/([a-z0-9]{8})(?:/|$)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reClypID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reClypID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Clyp из %s", u)
	}
	id := m[1]
	apiURL := "https://api.clyp.it/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Clyp API: %w", err)
	}
	return ParseMetadataJSON(raw, id, u.String())
}

type clypMeta struct {
	AudioFileID string  `json:"AudioFileId"`
	Title       string  `json:"Title"`
	Description string  `json:"Description"`
	Duration    float64 `json:"Duration"`
	MP3URL      string  `json:"Mp3Url"`
	OggURL      string  `json:"OggUrl"`
	SecureMP3   string  `json:"SecureMp3Url"`
	SecureOgg   string  `json:"SecureOggUrl"`
	User        struct {
		FirstName string `json:"FirstName"`
	} `json:"User"`
}

// ParseMetadataJSON разбирает JSON api.clyp.it/<id>.
func ParseMetadataJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var m clypMeta
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Clyp: %w", err)
	}
	id := m.AudioFileID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       m.Title,
		Description: m.Description,
		Uploader:    m.User.FirstName,
		Duration:    m.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "clyp",
	}
	mp3 := m.SecureMP3
	if mp3 == "" {
		mp3 = m.MP3URL
	}
	if mp3 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp3",
			URL:      mp3,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	ogg := m.SecureOgg
	if ogg == "" {
		ogg = m.OggURL
	}
	if ogg != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "ogg",
			URL:      ogg,
			Ext:      "ogg",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  160,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки Clyp %s не найдены", id)
	}
	return info, nil
}
