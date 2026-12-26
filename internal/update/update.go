// Package update — 1-to-1 аналог yt_dlp/update.py:
// проверка обновлений через GitHub Releases API, сравнение версий и проверка SHA256-хеша.
package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/godl/godl/internal/utils"
	"github.com/godl/godl/internal/version"
)

// ReleaseInfo описывает последний релиз godl из GitHub Releases API.
type ReleaseInfo struct {
	TagName string `json:"tag_name"`
	Name    string `json:"name"`
	HTMLURL string `json:"html_url"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Size               int64  `json:"size"`
	} `json:"assets"`
}

// Updater управляет проверкой и валидацией обновлений.
type Updater struct {
	Client  *utils.Client
	APIBase string
	Repo    string
}

// New создаёт Updater для репозитория godl.
func New(c *utils.Client) *Updater {
	if c == nil {
		c = utils.NewClient()
	}
	return &Updater{
		Client:  c,
		APIBase: "https://api.github.com",
		Repo:    "godl/godl",
	}
}

// CheckLatest запрашивает последний релиз и возвращает ReleaseInfo и флаг hasUpdate.
func (u *Updater) CheckLatest(ctx context.Context) (*ReleaseInfo, bool, error) {
	endpoint := strings.TrimRight(u.APIBase, "/") + "/repos/" + u.Repo + "/releases/latest"
	raw, err := u.Client.GetContext(ctx, endpoint, map[string]string{
		"Accept": "application/vnd.github+json",
	})
	if err != nil {
		return nil, false, fmt.Errorf("проверка обновлений: %w", err)
	}
	var rel ReleaseInfo
	if err := json.Unmarshal(raw, &rel); err != nil {
		return nil, false, fmt.Errorf("разбор ответа GitHub Releases: %w", err)
	}
	latest := strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
	current := strings.TrimPrefix(strings.TrimSpace(version.Version), "v")
	return &rel, latest != "" && latest != current, nil
}

// VerifySHA256 сверяет SHA-256 контрольную сумму скачанного бинарника.
func VerifySHA256(data []byte, expectedHex string) error {
	sum := sha256.Sum256(data)
	actual := hex.EncodeToString(sum[:])
	want := strings.ToLower(strings.TrimSpace(expectedHex))
	if actual != want {
		return fmt.Errorf("несовпадение SHA256: получено %s, ожидалось %s", actual, want)
	}
	return nil
}
