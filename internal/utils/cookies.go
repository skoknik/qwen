package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// LoadCookiesNetscape читает файл куки в формате Netscape/Mozilla
// (аналог --cookies из yt-dlp). Поддерживает #HttpOnly_ префикс.
func LoadCookiesNetscape(path string) ([]*http.Cookie, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []*http.Cookie
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "#HttpOnly_")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 7 {
			continue
		}
		c := &http.Cookie{
			Name:   fields[5],
			Value:  fields[6],
			Domain: fields[0],
			Path:   fields[2],
			Secure: strings.EqualFold(fields[3], "TRUE"),
		}
		if strings.HasPrefix(fields[1], "1") {
			c.Domain = "." + strings.TrimPrefix(c.Domain, ".")
		}
		out = append(out, c)
	}
	return out, nil
}

type cookieJSON struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain"`
	Path     string `json:"path"`
	Secure   bool   `json:"secure"`
	HTTPOnly bool   `json:"httpOnly"`
}

// LoadCookiesJSON читает экспорт куки в JSON-формате (расширения типа EditThisCookie,
// а также наш собственный формат сохранения).
func LoadCookiesJSON(path string) ([]*http.Cookie, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var list []cookieJSON
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("ошибка разбора JSON-куки: %w", err)
	}
	out := make([]*http.Cookie, 0, len(list))
	for _, ck := range list {
		out = append(out, &http.Cookie{
			Name: ck.Name, Value: ck.Value, Domain: ck.Domain,
			Path: ck.Path, Secure: ck.Secure,
		})
	}
	return out, nil
}

// SaveCookies пишет куки из http.ClientJar-ответов в Netscape-формате.
func SaveCookies(path string, cookies []*http.Cookie) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && filepath.Dir(path) != "." {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	fmt.Fprintln(f, "# Netscape HTTP Cookie File")
	for _, c := range cookies {
		domain := c.Domain
		flag := "FALSE"
		if strings.HasPrefix(domain, ".") {
			flag = "TRUE"
		}
		path := c.Path
		if path == "" {
			path = "/"
		}
		secure := "FALSE"
		if c.Secure {
			secure = "TRUE"
		}
		fmt.Fprintf(f, "%s\t%s\t%s\t%s\t0\t%s\t%s\n",
			domain, flag, path, secure, c.Name, c.Value)
	}
	return nil
}

// LoadCookies авто-определяет формат файла по расширению/содержимому.
func LoadCookies(path string) ([]*http.Cookie, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(string(b))
	if strings.HasPrefix(trimmed, "[") {
		return LoadCookiesJSON(path)
	}
	return LoadCookiesNetscape(path)
}
