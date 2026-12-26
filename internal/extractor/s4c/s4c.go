// Package s4c — экстрактор S4C Clic (Уэльс) s4c.cymru (1-to-1 аналог yt_dlp/extractor/s4c.py).
package s4c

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

func (e *Extractor) Name() string { return "s4c" }

func (e *Extractor) Domains() []string {
	return []string{"s4c.cymru", "www.s4c.cymru"}
}

var reS4CID = regexp.MustCompile(`/clic/programme/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reS4CID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reS4CID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID S4C из %s", u)
	}
	apiURL := "https://www.s4c.cymru/df/full_prog_details?lang=e&programme_id=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("S4C API: %w", err)
	}
	return ParseProgJSON(raw, m[1], u.String())
}

type s4cProg struct {
	FullProgDetails []struct {
		ProgrammeTitle string  `json:"programme_title"`
		FullBilling    string  `json:"full_billing"`
		DurationMin    float64 `json:"duration"`
		StreamURL      string  `json:"stream_url"`
	} `json:"full_prog_details"`
}

// ParseProgJSON разбирает JSON full_prog_details S4C Clic.
func ParseProgJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p s4cProg
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON S4C: %w", err)
	}
	if len(p.FullProgDetails) == 0 || p.FullProgDetails[0].StreamURL == "" {
		return nil, fmt.Errorf("поток S4C %s не найден", id)
	}
	d := p.FullProgDetails[0]
	return &model.VideoInfo{
		ID:          id,
		Title:       d.ProgrammeTitle,
		Description: d.FullBilling,
		Duration:    d.DurationMin * 60.0,
		Uploader:    "S4C",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "s4c",
		Formats: []model.Format{{
			ID: "hls", URL: d.StreamURL, ManifestURL: d.StreamURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
