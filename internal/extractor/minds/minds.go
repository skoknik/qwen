// Package minds — экстрактор Minds minds.com (1-to-1 аналог yt_dlp/extractor/minds.py).
package minds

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

func (e *Extractor) Name() string { return "minds" }

func (e *Extractor) Domains() []string {
	return []string{"minds.com", "www.minds.com"}
}

var reMindsID = regexp.MustCompile(`/(?:media|newsfeed|archive/view)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMindsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMindsID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Minds из %s", u)
	}
	id := m[1]
	apiURL := "https://www.minds.com/api/v1/entities/entity/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Minds API: %w", err)
	}
	return ParseEntityJSON(raw, id, u.String())
}

type mindsEntityResp struct {
	Entity struct {
		GUID        string `json:"guid"`
		Title       string `json:"title"`
		Message     string `json:"message"`
		Thumbnail   string `json:"thumbnail_src"`
		OwnerObj    struct {
			Username string `json:"username"`
			Name     string `json:"name"`
		} `json:"ownerObj"`
		Src map[string]string `json:"src"`
	} `json:"entity"`
}

// ParseEntityJSON разбирает JSON api/v1/entities/entity/<id> Minds.
func ParseEntityJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp mindsEntityResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Minds: %w", err)
	}
	ent := resp.Entity
	id := ent.GUID
	if id == "" {
		id = fallbackID
	}
	title := ent.Title
	if title == "" {
		title = ent.Message
	}
	if title == "" {
		title = "Minds " + id
	}
	uploader := ent.OwnerObj.Name
	if uploader == "" {
		uploader = ent.OwnerObj.Username
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ent.Message,
		Uploader:    uploader,
		UploaderID:  ent.OwnerObj.Username,
		Thumbnail:   ent.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "minds",
	}
	for k, u := range ent.Src {
		if u == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       k,
			URL:      u,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Minds %s не найдены", id)
	}
	return info, nil
}
