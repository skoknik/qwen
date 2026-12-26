// Базовые хелперы для всех экстракторов (1-to-1 аналог yt_dlp/extractor/common.py — InfoExtractor).
package extractor

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/utils"
)

// DownloadWebpage загружает HTML-страницу через opts.Client с опциональными заголовками.
func DownloadWebpage(ctx context.Context, rawURL string, opts *Options, headers map[string]string) (string, error) {
	c := clientFrom(opts)
	b, err := c.GetContext(ctx, rawURL, headers)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// DownloadJSON загружает JSON-документ и декодирует его в dst.
func DownloadJSON(ctx context.Context, rawURL string, opts *Options, headers map[string]string, dst any) error {
	c := clientFrom(opts)
	b, err := c.GetContext(ctx, rawURL, headers)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return fmt.Errorf("разбор JSON %s: %w", rawURL, err)
	}
	return nil
}

// SearchRegex возвращает первую совпавшую подгруппу регулярного выражения (аналог _search_regex).
func SearchRegex(pattern, text string) string {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return ""
	}
	m := re.FindStringSubmatch(text)
	if len(m) >= 2 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// HTMLSearchMeta ищет значение тега <meta name="..." / property="..." content="...">.
func HTMLSearchMeta(htmlDoc string, names ...string) string {
	for _, name := range names {
		escaped := regexp.QuoteMeta(name)
		p1 := `(?is)<meta[^>]+(?:name|property)=["']` + escaped + `["'][^>]+content=["']([^"']+)["']`
		if v := SearchRegex(p1, htmlDoc); v != "" {
			return html.UnescapeString(v)
		}
		p2 := `(?is)<meta[^>]+content=["']([^"']+)["'][^>]+(?:name|property)=["']` + escaped + `["']`
		if v := SearchRegex(p2, htmlDoc); v != "" {
			return html.UnescapeString(v)
		}
	}
	return ""
}

// OGSearchTitle возвращает og:title / twitter:title или <title> страницы.
func OGSearchTitle(htmlDoc string) string {
	if v := HTMLSearchMeta(htmlDoc, "og:title", "twitter:title"); v != "" {
		return v
	}
	if v := SearchRegex(`(?is)<title[^>]*>(.*?)</title>`, htmlDoc); v != "" {
		return html.UnescapeString(strings.TrimSpace(v))
	}
	return ""
}

// OGSearchDescription возвращает og:description / description.
func OGSearchDescription(htmlDoc string) string {
	return HTMLSearchMeta(htmlDoc, "og:description", "twitter:description", "description")
}

// OGSearchThumbnail возвращает og:image / twitter:image.
func OGSearchThumbnail(htmlDoc string) string {
	return HTMLSearchMeta(htmlDoc, "og:image", "og:image:secure_url", "twitter:image")
}

// OGSearchVideoURL возвращает og:video:secure_url / og:video:url / og:video.
func OGSearchVideoURL(htmlDoc string) string {
	return HTMLSearchMeta(htmlDoc, "og:video:secure_url", "og:video:url", "og:video")
}

func clientFrom(opts *Options) *utils.Client {
	if opts != nil && opts.Client != nil {
		return opts.Client
	}
	return utils.NewClient()
}
