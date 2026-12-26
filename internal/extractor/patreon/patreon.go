// Package patreon — экстрактор Patreon (1-to-1 аналог yt_dlp/extractor/patreon.py).
package patreon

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

func (e *Extractor) Name() string { return "patreon" }

func (e *Extractor) Domains() []string {
	return []string{"patreon.com"}
}

var rePostID = regexp.MustCompile(`/posts/(?:[^/?#]+-)?(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePostID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePostID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID поста Patreon из %s", u)
	}
	id := m[1]
	apiURL := "https://www.patreon.com/api/posts/" + id + "?include=media,user&fields[post]=title,content,embed,post_file,post_metadata,published_at"
	raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{
		"Accept":  "application/json",
		"Referer": u.String(),
	})
	if err != nil {
		return nil, fmt.Errorf("Patreon API: %w", err)
	}
	return ParsePostAPI(raw, id, u.String())
}

type patreonResp struct {
	Data struct {
		ID         string `json:"id"`
		Attributes struct {
			Title    string `json:"title"`
			PostFile struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"post_file"`
			Embed struct {
				URL string `json:"url"`
			} `json:"embed"`
		} `json:"attributes"`
	} `json:"data"`
	Included []struct {
		Type       string `json:"type"`
		Attributes struct {
			FullName    string `json:"full_name"`
			DownloadURL string `json:"download_url"`
			MimeType    string `json:"mimetype"`
			FileName    string `json:"file_name"`
		} `json:"attributes"`
	} `json:"included"`
}

// ParsePostAPI разбирает ответ /api/posts/{id} Patreon.
func ParsePostAPI(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var pr patreonResp
	if err := json.Unmarshal(data, &pr); err != nil {
		return nil, fmt.Errorf("разбор JSON Patreon: %w", err)
	}
	id := pr.Data.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      pr.Data.Attributes.Title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "patreon",
	}
	if pr.Data.Attributes.PostFile.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "post-file",
			URL:      pr.Data.Attributes.PostFile.URL,
			Ext:      "mp3",
			Protocol: "https",
			HasAudio: true,
			Quality:  192,
			Label:    pr.Data.Attributes.PostFile.Name,
		})
	}
	for i, inc := range pr.Included {
		if inc.Type == "user" && info.Uploader == "" {
			info.Uploader = inc.Attributes.FullName
		}
		if inc.Type == "media" && inc.Attributes.DownloadURL != "" {
			isVideo := inc.Attributes.MimeType == "video/mp4"
			ext := "mp3"
			if isVideo {
				ext = "mp4"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("media-%d", i),
				URL:      inc.Attributes.DownloadURL,
				Ext:      ext,
				MIMEType: inc.Attributes.MimeType,
				Protocol: "https",
				HasVideo: isVideo,
				HasAudio: true,
				Quality:  10000,
				Label:    inc.Attributes.FileName,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("медиафайлы Patreon не найдены (возможно пост закрыт подпиской — передайте --cookies)")
	}
	return info, nil
}
