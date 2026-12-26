// Package mixcloud — экстрактор Mixcloud (1-to-1 аналог yt_dlp/extractor/mixcloud.py).
package mixcloud

import (
	"context"
	"encoding/base64"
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

func (e *Extractor) Name() string { return "mixcloud" }

func (e *Extractor) Domains() []string {
	return []string{"mixcloud.com"}
}

const decryptKey = "IFYOUWANTTHEARTISTSTOGETPAIDDONOTDOWNLOADFROMMIXCLOUD"

var reShowPath = regexp.MustCompile(`^/([^/]+)/([^/]+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reShowPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reShowPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("некорректный URL Mixcloud: %s", u)
	}
	user, slug := m[1], m[2]
	q := fmt.Sprintf(`{"query":"{ cloudcastLookup(lookup: {username: \"%s\", slug: \"%s\"}) { id name audioLength owner { displayName } streamInfo { hlsUrl url } } }"}`, user, slug)
	resp, err := opts.Client.PostJSON("https://app.mixcloud.com/graphql", strings.NewReader(q))
	if err != nil {
		return nil, fmt.Errorf("Mixcloud GraphQL: %w", err)
	}
	defer resp.Body.Close()
	var buf strings.Builder
	tmp := make([]byte, 4096)
	for {
		n, rerr := resp.Body.Read(tmp)
		if n > 0 {
			buf.Write(tmp[:n])
		}
		if rerr != nil {
			break
		}
	}
	return ParseGraphQL([]byte(buf.String()), slug, u.String())
}

// DecryptURL расшифровывает XOR-кодированный URL потока Mixcloud (как в mixcloud.py).
func DecryptURL(encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	out := make([]byte, len(raw))
	for i, b := range raw {
		out[i] = b ^ decryptKey[i%len(decryptKey)]
	}
	return string(out), nil
}

type mcResp struct {
	Data struct {
		CloudcastLookup struct {
			ID          string  `json:"id"`
			Name        string  `json:"name"`
			AudioLength float64 `json:"audioLength"`
			Owner       struct {
				DisplayName string `json:"displayName"`
			} `json:"owner"`
			StreamInfo struct {
				HLSURL string `json:"hlsUrl"`
				URL    string `json:"url"`
			} `json:"streamInfo"`
		} `json:"cloudcastLookup"`
	} `json:"data"`
}

// ParseGraphQL разбирает ответ GraphQL Mixcloud и расшифровывает URL аудиопотоков.
func ParseGraphQL(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var mr mcResp
	if err := json.Unmarshal(data, &mr); err != nil {
		return nil, fmt.Errorf("разбор JSON Mixcloud: %w", err)
	}
	cc := mr.Data.CloudcastLookup
	id := cc.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      cc.Name,
		Uploader:   cc.Owner.DisplayName,
		Duration:   cc.AudioLength,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "mixcloud",
	}
	if cc.StreamInfo.URL != "" {
		if u, err := DecryptURL(cc.StreamInfo.URL); err == nil && strings.HasPrefix(u, "http") {
			info.Formats = append(info.Formats, model.Format{
				ID:       "http",
				URL:      u,
				Ext:      "m4a",
				VCodec:   "none",
				ACodec:   "aac",
				Protocol: "https",
				HasAudio: true,
				Quality:  256,
				Label:    "m4a",
			})
		}
	}
	if cc.StreamInfo.HLSURL != "" {
		if u, err := DecryptURL(cc.StreamInfo.HLSURL); err == nil && strings.HasPrefix(u, "http") {
			info.Formats = append(info.Formats, model.Format{
				ID:          "hls",
				URL:         u,
				ManifestURL: u,
				Ext:         "m4a",
				VCodec:      "none",
				ACodec:      "aac",
				Protocol:    "m3u8",
				HasAudio:    true,
				Quality:     200,
				Label:       "HLS audio",
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки Mixcloud не найдены")
	}
	return info, nil
}
