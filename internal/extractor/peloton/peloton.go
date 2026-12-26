// Package peloton — экстрактор тренировок Peloton members.onepeloton.com (1-to-1 аналог yt_dlp/extractor/peloton.py).
package peloton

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

func (e *Extractor) Name() string { return "peloton" }

func (e *Extractor) Domains() []string {
	return []string{"onepeloton.com", "members.onepeloton.com", "members.onepeloton.co.uk"}
}

var rePelotonID = regexp.MustCompile(`/classes/[^/?#]+(?:\?modal=classDetailsModal&classId=|/)([0-9a-fA-F]{32})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePelotonID.MatchString(u.String())
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePelotonID.FindStringSubmatch(u.String())
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID класса Peloton из %s", u)
	}
	apiURL := "https://api.onepeloton.com/api/ride/" + m[1] + "/details"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Peloton API: %w", err)
	}
	return ParseRideJSON(raw, m[1], u.String())
}

type pelotonDetails struct {
	Ride struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		ImageURL    string  `json:"image_url"`
		VodStream   string  `json:"vod_stream_url"`
		Instructor  struct {
			Name string `json:"name"`
		} `json:"instructor"`
	} `json:"ride"`
}

// ParseRideJSON разбирает JSON api.onepeloton.com/api/ride/<id>/details.
func ParseRideJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var d pelotonDetails
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("разбор JSON Peloton: %w", err)
	}
	r := d.Ride
	id := r.ID
	if id == "" {
		id = fallbackID
	}
	if r.VodStream == "" {
		return nil, fmt.Errorf("поток Peloton %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       r.Title,
		Description: r.Description,
		Uploader:    r.Instructor.Name,
		Duration:    r.Duration,
		Thumbnail:   r.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "peloton",
		Formats: []model.Format{{
			ID: "hls", URL: r.VodStream, ManifestURL: r.VodStream,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
