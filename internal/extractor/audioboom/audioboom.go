// Package audioboom — экстрактор AudioBoom audioboom.com (1-to-1 аналог yt_dlp/extractor/audioboom.py).
package audioboom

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

func (e *Extractor) Name() string { return "audioboom" }

func (e *Extractor) Domains() []string {
	return []string{"audioboom.com", "www.audioboom.com", "embeds.audioboom.com"}
}

var reAudioBoomID = regexp.MustCompile(`/(?:posts|boos)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAudioBoomID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAudioBoomID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID AudioBoom из %s", u)
	}
	id := m[1]
	apiURL := "https://api.audioboom.com/audio_clips/" + id + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("AudioBoom API: %w", err)
	}
	return ParseClipJSON(raw, id, u.String())
}

type audioboomResp struct {
	Body struct {
		AudioClip struct {
			ID          json.Number `json:"id"`
			Title       string      `json:"title"`
			Description string      `json:"description"`
			Duration    float64     `json:"duration"`
			URLs        struct {
				HighMP3 string `json:"high_mp3"`
				WaveImg string `json:"wave_img"`
				Image   string `json:"post_image"`
			} `json:"urls"`
			User struct {
				Username string `json:"username"`
			} `json:"user"`
		} `json:"audio_clip"`
	} `json:"body"`
}

// ParseClipJSON разбирает ответ api.audioboom.com/audio_clips/<id>.json.
func ParseClipJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp audioboomResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON AudioBoom: %w", err)
	}
	clip := resp.Body.AudioClip
	id := clip.ID.String()
	if id == "" {
		id = fallbackID
	}
	if clip.URLs.HighMP3 == "" {
		return nil, fmt.Errorf("MP3 поток AudioBoom %s не найден", id)
	}
	thumb := clip.URLs.Image
	if thumb == "" {
		thumb = clip.URLs.WaveImg
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       clip.Title,
		Description: clip.Description,
		Uploader:    clip.User.Username,
		Duration:    clip.Duration,
		Thumbnail:   thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "audioboom",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      clip.URLs.HighMP3,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}
