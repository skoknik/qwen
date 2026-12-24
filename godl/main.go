// godl — лёгкий загрузчик видео в духе yt-dlp, написанный на Go.
//
// Поддержка: YouTube (через извлечение player response),
// а также любой прямой URL на видеофайл.
//
// Использование:
//
//	godl <URL> [-o выходной_файл] [-f формат] [-i] (только инфо)
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"

// ---------- Модели ----------

type Format struct {
	Itag       int    `json:"itag"`
	URL        string `json:"url"`
	MimeType   string `json:"mimeType"`
	Codec      string `json:"codec"`
	Resolution string `json:"resolution"`
	FPS        int    `json:"fps"`
	Quality    string `json:"quality"`
	HasVideo   bool   `json:"hasVideo"`
	HasAudio   bool   `json:"hasAudio"`
	Filesize   int64  `json:"filesize"`
	Label      string `json:"label"`
}

type VideoInfo struct {
	ID       string
	Title    string
	Duration float64
	Formats  []Format
}

// ---------- HTTP ----------

var client = &http.Client{Timeout: 30 * time.Second}

func fetch(url string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d для %s", resp.StatusCode, url)
	}
	return io.ReadAll(resp.Body)
}

// ---------- YouTube ----------

var rePlayerResponse = regexp.MustCompile(`ytInitialPlayerResponse\s*=\s*(\{.+?\})\s*;`)
var reYouTubeID = regexp.MustCompile(`(?:v=|youtu\.be/|shorts/)([A-Za-z0-9_-]{11})`)

func extractYouTubeID(rawURL string) (string, error) {
	m := reYouTubeID.FindStringSubmatch(rawURL)
	if m == nil {
		return "", fmt.Errorf("не удалось извлечь ID видео из URL: %s", rawURL)
	}
	return m[1], nil
}

func parseYouTubeDuration(s string) float64 {
	// ISO 8601, например PT4M12S
	var h, m, sec float64
	fmt.Sscanf(s, "PT%dH%dM%dS", &h, &m, &sec)
	if !strings.Contains(s, "M") && strings.Contains(s, "S") {
		fmt.Sscanf(s, "PT%dS", &sec)
	}
	return h*3600 + m*60 + sec
}

func getYouTubeInfo(videoURL string) (*VideoInfo, error) {
	id, err := extractYouTubeID(videoURL)
	if err != nil {
		return nil, err
	}

	watchURL := "https://www.youtube.com/watch?v=" + id
	html, err := fetch(watchURL, nil)
	if err != nil {
		return nil, err
	}

	m := rePlayerResponse.FindSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("player response не найден (возможно, изменилась разметка страницы)")
	}

	var pr struct {
		VideoDetails struct {
			VideoID    string `json:"videoId"`
			Title      string `json:"title"`
			LengthSecs string `json:"lengthSeconds"`
		} `json:"videoDetails"`
		StreamingData struct {
			Formats []struct {
				Itag          int    `json:"itag"`
				URL           string `json:"url"`
				MimeType      string `json:"mimeType"`
				Fps           int    `json:"fps"`
				Quality       string `json:"quality"`
				ContentLength string `json:"contentLength"`
				HasVideo      bool   `json:"hasVideo"`
				HasAudio      bool   `json:"hasAudio"`
			} `json:"formats"`
			AdaptiveFormats []struct {
				Itag          int    `json:"itag"`
				URL           string `json:"url"`
				MimeType      string `json:"mimeType"`
				Fps           int    `json:"fps"`
				Quality       string `json:"quality"`
				ContentLength string `json:"contentLength"`
			} `json:"adaptiveFormats"`
		} `json:"streamingData"`
	}
	if err := json.Unmarshal(m[1], &pr); err != nil {
		return nil, fmt.Errorf("ошибка разбора player response: %w", err)
	}

	info := &VideoInfo{
		ID:       pr.VideoDetails.VideoID,
		Title:    pr.VideoDetails.Title,
		Duration: mustFloat(pr.VideoDetails.LengthSecs),
	}

	codecOf := func(mime string) string {
		if i := strings.Index(mime, `codecs="`); i >= 0 {
			rest := mime[i+8:]
			if j := strings.Index(rest, `"`); j >= 0 {
				return rest[:j]
			}
		}
		return mime
	}

	for _, f := range pr.StreamingData.Formats {
		size, _ := strconv.ParseInt(f.ContentLength, 10, 64)
		res := "audio"
		if f.HasVideo || f.Quality != "" && f.Quality != "tiny" {
			res = f.Quality + "p"
			if f.Fps > 0 {
				res += strconv.Itoa(f.Fps)
			}
		}
		info.Formats = append(info.Formats, Format{
			Itag: f.Itag, URL: f.URL, MimeType: f.MimeType,
			Codec: codecOf(f.MimeType), Resolution: res, FPS: f.Fps,
			Quality: f.Quality, HasVideo: f.HasVideo, HasAudio: f.HasAudio,
			Filesize: size, Label: fmt.Sprintf("%s (%s)", res, codecOf(f.MimeType)),
		})
	}
	for _, f := range pr.StreamingData.AdaptiveFormats {
		size, _ := strconv.ParseInt(f.ContentLength, 10, 64)
		isVideo := strings.Contains(f.MimeType, "video")
		res := "audio only"
		if isVideo {
			res = f.Quality + "p"
			if f.Fps > 0 {
				res += "/" + strconv.Itoa(f.Fps) + "fps"
			}
		}
		info.Formats = append(info.Formats, Format{
			Itag: f.Itag, URL: f.URL, MimeType: f.MimeType,
			Codec: codecOf(f.MimeType), Resolution: res, FPS: f.Fps,
			Quality: f.Quality, HasVideo: isVideo, HasAudio: !isVideo,
			Filesize: size, Label: fmt.Sprintf("%s (%s)", res, codecOf(f.MimeType)),
		})
	}
	return info, nil
}

func mustFloat(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// ---------- Выбор формата ----------

func pickBest(formats []Format) *Format {
	score := func(f Format) int64 {
		s := int64(0)
		if f.HasVideo {
			s += 1_000_000
		}
		if f.HasAudio {
			s += 100_000
		}
		h, _ := strconv.Atoi(strings.TrimSuffix(f.Quality, "p"))
		s += int64(h)
		return s
	}
	var best *Format
	for i := range formats {
		if best == nil || score(formats[i]) > score(*best) {
			best = &formats[i]
		}
	}
	return best
}

// ---------- Скачивание с прогрессом ----------

func sanitize(name string) string {
	re := regexp.MustCompile(`[\\/:*?"<>|]`)
	name = re.ReplaceAllString(name, "_")
	name = strings.TrimSpace(name)
	if len(name) > 150 {
		name = name[:150]
	}
	return name
}

func extFromMime(mime string) string {
	switch {
	case strings.Contains(mime, "mp4"):
		return ".mp4"
	case strings.Contains(mime, "webm"):
		return ".webm"
	case strings.Contains(mime, "audio/mp4"):
		return ".m4a"
	default:
		return ".mp4"
	}
}

func downloadFile(dlURL string, dest string) error {
	req, err := http.NewRequest("GET", dlURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d при скачивании", resp.StatusCode)
	}

	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()

	total := resp.ContentLength
	buf := make([]byte, 256*1024)
	var done int64
	start := time.Now()
	lastPrint := time.Now()

	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return werr
			}
			done += int64(n)
			if time.Since(lastPrint) > 200*time.Millisecond {
				pct := 0.0
				bar := ""
				if total > 0 {
					pct = float64(done) / float64(total) * 100
					filled := int(pct / 100 * 30)
					bar = "[" + strings.Repeat("=", filled) + strings.Repeat(" ", 30-filled) + "]"
				}
				speed := float64(done) / time.Since(start).Seconds() / 1024 / 1024
				fmt.Printf("\r%s %6.1f%%  %5.1f MiB/s  %s   ",
					bar, pct, speed, humanSize(done))
				lastPrint = time.Now()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	fmt.Printf("\r%s 100.0%%  готово: %s (%s)\n",
		strings.Repeat("=", 32), dest, humanSize(done))
	return nil
}

func humanSize(b int64) string {
	mb := float64(b) / 1024 / 1024
	if mb >= 1 {
		return fmt.Sprintf("%.1f MiB", mb)
	}
	return fmt.Sprintf("%.1f KiB", float64(b)/1024)
}

// ---------- Main ----------

func main() {
	out := flag.String("o", "", "имя выходного файла")
	showFormats := flag.Bool("F", false, "показать список форматов и выйти")
	infoOnly := flag.Bool("i", false, "только информация, без скачивания")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "godl — загрузчик видео (аналог yt-dlp на Go)\n\n"+
			"Использование: godl [опции] <URL>\n\nОпции:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}
	target := flag.Arg(0)

	u, err := url.Parse(target)
	isDirect := err == nil && (u.Scheme == "http" || u.Scheme == "https") &&
		(strings.Contains(u.Path, ".mp4") || strings.Contains(u.Path, ".webm") ||
			strings.Contains(u.Path, ".mkv") || strings.Contains(u.Path, ".m4a"))

	var info *VideoInfo
	if isDirect {
		info = &VideoInfo{Title: filepath.Base(u.Path), Formats: []Format{{
			URL: target, HasVideo: true, HasAudio: true, MimeType: "video/mp4",
			Resolution: "direct", Label: "прямая ссылка",
		}}}
	} else if strings.Contains(target, "youtube.com") || strings.Contains(target, "youtu.be") {
		info, err = getYouTubeInfo(target)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка:", err)
			os.Exit(1)
		}
	} else {
		fmt.Fprintln(os.Stderr, "Пока поддерживаются только YouTube и прямые ссылки на видеофайлы.")
		os.Exit(1)
	}

	fmt.Printf("Название: %s\nID: %s\nДлительность: %.0f сек\nФорматов: %d\n",
		info.Title, info.ID, info.Duration, len(info.Formats))

	if *showFormats {
		fmt.Println("\nitag  разрешение        размер      кодек")
		for _, f := range info.Formats {
			fmt.Printf("%-5d %-18s %-11s %s\n", f.Itag, f.Resolution, humanSize(f.Filesize), f.Codec)
		}
		return
	}
	if *infoOnly {
		return
	}

	best := pickBest(info.Formats)
	if best == nil {
		fmt.Fprintln(os.Stderr, "Подходящих форматов не найдено.")
		os.Exit(1)
	}
	fmt.Printf("Скачиваю лучший формат: itag=%d %s\n", best.Itag, best.Label)

	dest := *out
	if dest == "" {
		ext := extFromMime(best.MimeType)
		if ext == ".mp4" && strings.Contains(best.MimeType, "audio") {
			ext = ".m4a"
		}
		dest = sanitize(info.Title) + ext
	}
	if err := downloadFile(best.URL, dest); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка скачивания:", err)
		os.Exit(1)
	}
}
