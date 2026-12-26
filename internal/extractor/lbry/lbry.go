// Package lbry — экстрактор Odysee / LBRY (1-to-1 аналог yt_dlp/extractor/lbry.py).
package lbry

import (
	"bytes"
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

func (e *Extractor) Name() string { return "lbry" }

func (e *Extractor) Domains() []string {
	return []string{"odysee.com", "lbry.tv"}
}

var reLBRYClaim = regexp.MustCompile(`^/(?:@[^/]+/)?[^/]+:[a-f0-9]+`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLBRYClaim.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	claimPath := strings.TrimLeft(u.Path, "/")
	lbryURL := "lbry://" + strings.ReplaceAll(claimPath, ":", "#")
	payload, _ := json.Marshal(map[string]any{
		"method": "resolve",
		"params": map[string]any{"urls": []string{lbryURL}},
	})
	resp, err := opts.Client.PostJSON("https://api.na-backend.odysee.com/api/v1/proxy?m=resolve", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("Odysee/LBRY resolve API: %w", err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Odysee HTTP %d", resp.StatusCode)
	}
	return ParseResolveJSON(buf.Bytes(), lbryURL, u.String())
}

type lbryResolve struct {
	Result map[string]struct {
		ClaimID string `json:"claim_id"`
		Name    string `json:"name"`
		Value   struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Thumbnail   struct {
				URL string `json:"url"`
			} `json:"thumbnail"`
			Video struct {
				Duration int `json:"duration"`
				Width    int `json:"width"`
				Height   int `json:"height"`
			} `json:"video"`
			Source struct {
				MediaType string `json:"media_type"`
				SDHash    string `json:"sd_hash"`
			} `json:"source"`
		} `json:"value"`
		SigningChannel struct {
			Name string `json:"name"`
		} `json:"signing_channel"`
	} `json:"result"`
}

// ParseResolveJSON разбирает JSON-RPC ответ Odysee/LBRY resolve.
func ParseResolveJSON(data []byte, lbryURL, pageURL string) (*model.VideoInfo, error) {
	var r lbryResolve
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON LBRY: %w", err)
	}
	claim, ok := r.Result[lbryURL]
	if !ok {
		for _, c := range r.Result {
			claim = c
			ok = true
			break
		}
	}
	if !ok || claim.ClaimID == "" {
		return nil, fmt.Errorf("claim LBRY не найден для %s", lbryURL)
	}
	title := claim.Value.Title
	if title == "" {
		title = claim.Name
	}
	streamURL := fmt.Sprintf("https://player.odycdn.com/api/v4/streams/free/%s/%s/%s",
		url.PathEscape(claim.Name), claim.ClaimID, claim.Value.Source.SDHash)
	return &model.VideoInfo{
		ID:          claim.ClaimID,
		Title:       title,
		Description: claim.Value.Description,
		Uploader:    claim.SigningChannel.Name,
		Thumbnail:   claim.Value.Thumbnail.URL,
		Duration:    float64(claim.Value.Video.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "lbry",
		Formats: []model.Format{{
			ID:       "odysee-stream",
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: "https",
			Width:    claim.Value.Video.Width,
			Height:   claim.Value.Video.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + claim.Value.Video.Height,
		}},
	}, nil
}
