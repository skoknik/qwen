// Package dtube — экстрактор DTube d.tube (1-to-1 аналог yt_dlp/extractor/dtube.py).
package dtube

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

func (e *Extractor) Name() string { return "dtube" }

func (e *Extractor) Domains() []string {
	return []string{"d.tube", "www.d.tube"}
}

var reDTubeID = regexp.MustCompile(`/v/([^/]+)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDTubeID.MatchString(u.Path) || reDTubeID.MatchString(u.Fragment)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	target := u.Fragment
	if target == "" {
		target = u.Path
	}
	m := reDTubeID.FindStringSubmatch(target)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID DTube из %s", u)
	}
	author, permlink := m[1], m[2]
	apiURL := fmt.Sprintf("https://avalon.d.tube/content/%s/%s", url.PathEscape(author), url.PathEscape(permlink))
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("DTube Avalon API: %w", err)
	}
	return ParseContentJSON(raw, author, permlink, u.String())
}

type dtubeContent struct {
	Author string `json:"author"`
	Link   string `json:"link"`
	JSON   struct {
		Title string  `json:"title"`
		Desc  string  `json:"desc"`
		Dur   float64 `json:"dur"`
		Files struct {
			IPFS struct {
				Vid map[string]string `json:"vid"`
				Img map[string]string `json:"img"`
				GW  string            `json:"gw"`
			} `json:"ipfs"`
		} `json:"files"`
	} `json:"json"`
}

// ParseContentJSON разбирает JSON узла Avalon DTube и строит IPFS-ссылки на видео.
func ParseContentJSON(data []byte, author, permlink, pageURL string) (*model.VideoInfo, error) {
	var c dtubeContent
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("разбор JSON DTube: %w", err)
	}
	gw := c.JSON.Files.IPFS.GW
	if gw == "" {
		gw = "https://player.d.tube/ipfs"
	}
	var thumb string
	if img := c.JSON.Files.IPFS.Img["360"]; img != "" {
		thumb = gw + "/" + img
	} else if img := c.JSON.Files.IPFS.Img["118"]; img != "" {
		thumb = gw + "/" + img
	}
	info := &model.VideoInfo{
		ID:          author + "/" + permlink,
		Title:       c.JSON.Title,
		Description: c.JSON.Desc,
		Uploader:    author,
		Duration:    c.JSON.Dur,
		Thumbnail:   thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dtube",
	}
	for res, hash := range c.JSON.Files.IPFS.Vid {
		if hash == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "ipfs-" + res,
			Label:    res,
			URL:      gw + "/" + hash,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("IPFS потоки DTube %s/%s не найдены", author, permlink)
	}
	return info, nil
}
