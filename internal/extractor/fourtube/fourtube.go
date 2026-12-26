// Package fourtube — экстрактор 4tube 4tube.com (1-to-1 аналог yt_dlp/extractor/fourtube.py).
package fourtube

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

func (e *Extractor) Name() string { return "fourtube" }

func (e *Extractor) Domains() []string {
	return []string{"4tube.com", "www.4tube.com", "fux.com", "porntube.com"}
}

var reFourTubeID = regexp.MustCompile(`/(?:videos|embed)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFourTubeID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "fourtube"
	if m := reFourTubeID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://tkn.kodicdn.com/%s/desktop/1080+720+480+360", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("FourTube: %w", err)
	}
	return ParseTokenMapJSON(raw, id, u.String())
}

type fourTubeEntry struct {
	Token string `json:"token"`
}

// ParseTokenMapJSON разбирает карту качеств и токенов 4tube.
func ParseTokenMapJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var data map[string]fourTubeEntry
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, fmt.Errorf("разбор JSON FourTube: %w", err)
	}
	var formats []model.Format
	for res, entry := range data {
		if strings.TrimSpace(entry.Token) == "" {
			continue
		}
		h := 480
		switch res {
		case "1080":
			h = 1080
		case "720":
			h = 720
		case "360":
			h = 360
		}
		formats = append(formats, model.Format{
			ID:       "fourtube-" + res + "p",
			URL:      entry.Token,
			Ext:      "mp4",
			Height:   h,
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки FourTube %s не найдены", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      "FourTube " + id,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "fourtube",
		Formats:    formats,
	}, nil
}
