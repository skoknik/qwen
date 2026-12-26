// Package xiaohongshu — экстрактор Xiaohongshu / RED xiaohongshu.com (1-to-1 аналог yt_dlp/extractor/xiaohongshu.py).
package xiaohongshu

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

func (e *Extractor) Name() string { return "xiaohongshu" }

func (e *Extractor) Domains() []string {
	return []string{"xiaohongshu.com", "www.xiaohongshu.com", "xhslink.com"}
}

var reXHSID = regexp.MustCompile(`/(?:explore|discovery/item|notes)/([a-f0-9]{16,32})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reXHSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reXHSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Xiaohongshu из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Xiaohongshu webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var reXHSState = regexp.MustCompile(`window\.__INITIAL_STATE__\s*=\s*(\{.*?\})\s*</script>`)

type xhsNote struct {
	Note struct {
		Title string `json:"title"`
		Desc  string `json:"desc"`
		User  struct {
			Nickname string `json:"nickname"`
		} `json:"user"`
		Video struct {
			Media struct {
				Stream struct {
					H264 []struct {
						MasterURL string `json:"masterUrl"`
						Width     int    `json:"width"`
						Height    int    `json:"height"`
					} `json:"h264"`
				} `json:"stream"`
			} `json:"media"`
		} `json:"video"`
	} `json:"note"`
}

// ParseWebpage разбирает страницу Xiaohongshu и window.__INITIAL_STATE__.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "xiaohongshu",
	}
	if m := reXHSState.FindStringSubmatch(htmlDoc); m != nil {
		var st xhsNote
		if err := json.Unmarshal([]byte(m[1]), &st); err == nil {
			n := st.Note
			if n.Title != "" {
				info.Title = n.Title
			}
			if n.Desc != "" {
				info.Description = n.Desc
			}
			if n.User.Nickname != "" {
				info.Uploader = n.User.Nickname
			}
			for i, s := range n.Video.Media.Stream.H264 {
				if s.MasterURL == "" {
					continue
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       fmt.Sprintf("xhs-h264-%d", i),
					URL:      s.MasterURL,
					Ext:      "mp4",
					Protocol: "https",
					Width:    s.Width,
					Height:   s.Height,
					HasVideo: true,
					HasAudio: true,
					Quality:  10000 + s.Height,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		if v := extractor.OGSearchVideoURL(htmlDoc); v != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       "xhs-og",
				URL:      v,
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Xiaohongshu %s не найдены", id)
	}
	return info, nil
}
