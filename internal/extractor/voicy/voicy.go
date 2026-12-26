// Package voicy — экстрактор Voicy (Япония) voicy.jp (1-to-1 аналог yt_dlp/extractor/voicy.py).
package voicy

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

func (e *Extractor) Name() string { return "voicy" }

func (e *Extractor) Domains() []string {
	return []string{"voicy.jp", "www.voicy.jp"}
}

var reVoicyID = regexp.MustCompile(`/channel/(\d+)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVoicyID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVoicyID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Voicy из %s", u)
	}
	apiURL := "https://vmw.api.voicy.jp/articles_list?channel_id=" + m[1] + "&pid=" + m[2]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Voicy API: %w", err)
	}
	return ParseArticleJSON(raw, m[2], u.String())
}

type voicyResp struct {
	Value struct {
		PlaylistID    int     `json:"PlaylistId"`
		PlaylistName  string  `json:"PlaylistName"`
		SpeakerName   string  `json:"SpeakerName"`
		Thumbnail     string  `json:"Thumbnail"`
		MediaDuration float64 `json:"MediaDuration"`
		VoiceData     []struct {
			VoiceFile string `json:"VoiceFile"`
			VoiceHLS  string `json:"VoiceHls"`
		} `json:"VoiceData"`
	} `json:"Value"`
}

// ParseArticleJSON разбирает JSON аудиовыпуска Voicy API.
func ParseArticleJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp voicyResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Voicy: %w", err)
	}
	v := resp.Value
	id := fallbackID
	if v.PlaylistID > 0 {
		id = fmt.Sprintf("%d", v.PlaylistID)
	}
	uploader := v.SpeakerName
	if uploader == "" {
		uploader = "Voicy"
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.PlaylistName,
		Duration:   v.MediaDuration,
		Thumbnail:  v.Thumbnail,
		Uploader:   uploader,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "voicy",
	}
	for i, vd := range v.VoiceData {
		if vd.VoiceHLS != "" {
			info.Formats = append(info.Formats, model.Format{
				ID: fmt.Sprintf("hls-%d", i), URL: vd.VoiceHLS, ManifestURL: vd.VoiceHLS,
				Ext: "m4a", Protocol: "m3u8", HasVideo: false, HasAudio: true, Quality: 320,
			})
		}
		if vd.VoiceFile != "" {
			info.Formats = append(info.Formats, model.Format{
				ID: fmt.Sprintf("mp3-%d", i), URL: vd.VoiceFile,
				Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 256,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки Voicy %s не найдены", id)
	}
	return info, nil
}
