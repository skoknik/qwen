// Package blackboardcollaborate — экстрактор записей Blackboard Collaborate bbcollab.com (1-to-1 аналог yt_dlp/extractor/blackboardcollaborate.py).
package blackboardcollaborate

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

func (e *Extractor) Name() string { return "blackboardcollaborate" }

func (e *Extractor) Domains() []string {
	return []string{"bbcollab.com", "us.bbcollab.com", "eu.bbcollab.com", "ca.bbcollab.com", "au.bbcollab.com"}
}

var reBBCollabID = regexp.MustCompile(`/recording/([0-9a-fA-F]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBBCollabID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBBCollabID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID записи Blackboard Collaborate из %s", u)
	}
	apiURL := fmt.Sprintf("https://%s/collab/api/csa/recordings/%s/data", u.Host, m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Blackboard Collaborate API: %w", err)
	}
	return ParseRecordingJSON(raw, m[1], u.String())
}

type bbRecording struct {
	UID        string  `json:"uid"`
	Name       string  `json:"name"`
	DurationMS float64 `json:"duration"`
	Streams    map[string]string `json:"streams"`
}

// ParseRecordingJSON разбирает JSON записи Blackboard Collaborate.
func ParseRecordingJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r bbRecording
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Blackboard Collaborate: %w", err)
	}
	id := r.UID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      r.Name,
		Duration:   r.DurationMS / 1000.0,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "blackboardcollaborate",
	}
	for k, v := range r.Streams {
		if v == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID: "bbc-" + k, URL: v,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Blackboard Collaborate %s не найдены", id)
	}
	return info, nil
}
