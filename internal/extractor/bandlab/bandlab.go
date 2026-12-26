// Package bandlab — экстрактор BandLab bandlab.com (1-to-1 аналог yt_dlp/extractor/bandlab.py).
package bandlab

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

func (e *Extractor) Name() string { return "bandlab" }

func (e *Extractor) Domains() []string {
	return []string{"bandlab.com", "www.bandlab.com"}
}

var (
	reBandLabPost  = regexp.MustCompile(`/post/([0-9a-f-]{36})`)
	reBandLabTrack = regexp.MustCompile(`/track/([0-9a-f-]{36})`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBandLabPost.MatchString(u.Path) || reBandLabTrack.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	var id string
	if m := reBandLabPost.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	} else if m := reBandLabTrack.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID BandLab из %s", u)
	}
	apiURL := "https://www.bandlab.com/api/v1.3/posts/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("BandLab API: %w", err)
	}
	return ParsePostJSON(raw, id, u.String())
}

type bandLabPost struct {
	ID      string `json:"id"`
	Caption string `json:"caption"`
	Creator struct {
		Name     string `json:"name"`
		Username string `json:"username"`
	} `json:"creator"`
	Revision struct {
		ID          string `json:"id"`
		Description string `json:"description"`
		Song        struct {
			Name    string `json:"name"`
			Picture struct {
				URL string `json:"url"`
			} `json:"picture"`
		} `json:"song"`
		Mixdown struct {
			File     string  `json:"file"`
			Duration float64 `json:"duration"`
		} `json:"mixdown"`
	} `json:"revision"`
	Track struct {
		Name    string `json:"name"`
		Sample  struct {
			AudioURL string  `json:"audioUrl"`
			Duration float64 `json:"duration"`
		} `json:"sample"`
	} `json:"track"`
}

// ParsePostJSON разбирает JSON api/v1.3/posts/<id> BandLab.
func ParsePostJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var post bandLabPost
	if err := json.Unmarshal(data, &post); err != nil {
		return nil, fmt.Errorf("разбор JSON BandLab: %w", err)
	}
	id := post.ID
	if id == "" {
		id = fallbackID
	}
	title := post.Revision.Song.Name
	if title == "" {
		title = post.Track.Name
	}
	if title == "" {
		title = post.Caption
	}
	if title == "" {
		title = "BandLab " + id
	}
	audioURL := post.Revision.Mixdown.File
	duration := post.Revision.Mixdown.Duration
	if audioURL == "" {
		audioURL = post.Track.Sample.AudioURL
		duration = post.Track.Sample.Duration
	}
	if audioURL == "" {
		return nil, fmt.Errorf("аудиопоток BandLab %s не найден", id)
	}
	uploader := post.Creator.Name
	if uploader == "" {
		uploader = post.Creator.Username
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: post.Revision.Description,
		Uploader:    uploader,
		UploaderID:  post.Creator.Username,
		Duration:    duration,
		Thumbnail:   post.Revision.Song.Picture.URL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bandlab",
		Formats: []model.Format{{
			ID:       "mixdown",
			URL:      audioURL,
			Ext:      "m4a",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}
