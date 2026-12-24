// Package cli — разбор аргументов и основной конвейер godl.
package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/downloader"
	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/extractor/generic"
	_ "github.com/godl/godl/internal/extractor/youtube" // регистрация
	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

// Version — версия сборки.
const Version = "0.1.0-dev"

type options struct {
	Output      string
	Silent      bool
	Info        bool
	ListFormats bool
	DumpJSON    bool
	Format      string
	Retries     int
}

// Run — точка входа CLI. Возвращает код выхода.
func Run(args []string) int {
	fs := flag.NewFlagSet("godl", flag.ContinueOnError)
	var o options
	fs.StringVar(&o.Output, "o", "", "выходной файл или шаблон '%(title)s.%(ext)s'")
	fs.BoolVar(&o.Silent, "q", false, "тихий режим")
	fs.BoolVar(&o.Info, "I", false, "только информация (без скачивания)")
	fs.BoolVar(&o.ListFormats, "F", false, "список форматов")
	fs.BoolVar(&o.DumpJSON, "j", false, "дамп info_dict в JSON")
	fs.StringVar(&o.Format, "f", "best", "селектор формата: best, worst, <format_id>, direct")
	fs.IntVar(&o.Retries, "retries", 3, "число повторов HTTP-запросов")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, `godl %s — загрузчик видео (переписывание yt-dlp на Go)

Использование: godl [опции] URL [URL...]

Опции:
`, Version)
		fs.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nЗарегистрированные экстракторы: %s\n", strings.Join(extractor.Names(), ", "))
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return 2
	}

	client := utils.NewClient()
	client.Retries = o.Retries
	dl := downloader.New(client)
	opts := &extractor.Options{Client: client}

	exitCode := 0
	for _, raw := range fs.Args() {
		if err := processURL(context.Background(), raw, opts, dl, &o); err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] %s: %v\n", raw, err)
			exitCode = 1
		}
	}
	return exitCode
}

func processURL(ctx context.Context, raw string, opts *extractor.Options, dl *downloader.Downloader, o *options) error {
	info, err := resolve(ctx, raw, opts)
	if err != nil {
		return err
	}

	if o.DumpJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(info)
	}
	if !o.Silent {
		printInfo(info)
	}
	if o.ListFormats {
		printFormats(info.Formats)
		return nil
	}
	if o.Info {
		return nil
	}
	if len(info.Entries) > 0 {
		for _, e := range info.Entries {
			si := *e
			si.Requested = true
			if err := download(ctx, &si, dl, o); err != nil {
				fmt.Fprintf(os.Stderr, "[ошибка] entry %s: %v\n", e.ID, err)
			}
		}
		return nil
	}
	return download(ctx, info, dl, o)
}

func resolve(ctx context.Context, raw string, opts *extractor.Options) (*model.VideoInfo, error) {
	if extractor.IsDirectURL(raw) {
		u, _ := url.Parse(raw)
		ext := strings.TrimPrefix(filepath.Ext(u.Path), ".")
		return &model.VideoInfo{
			ID: raw, Title: strings.TrimSuffix(filepath.Base(u.Path), "."+ext),
			Extractor: "generic-direct", URL: raw,
			Formats: []model.Format{{ID: "direct", URL: raw, Ext: ext,
				HasVideo: true, HasAudio: true, Protocol: u.Scheme, Label: "прямая ссылка"}},
		}, nil
	}
	e, u, err := extractor.Lookup(raw)
	if err != nil {
		// Fallback: пробуем generic-извлечение с самой страницы.
		g := &generic.Extractor{}
		return g.ExtractAny(ctx, raw, opts)
	}
	info, err := e.Extract(ctx, u, opts)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", e.Name(), err)
	}
	return info, nil
}

func printInfo(info *model.VideoInfo) {
	fmt.Printf("[%s] ID: %s\n", info.Extractor, info.ID)
	if info.Title != "" {
		fmt.Printf("Название:   %s\n", info.Title)
	}
	if info.Uploader != "" {
		fmt.Printf("Канал:      %s\n", info.Uploader)
	}
	if info.Duration > 0 {
		m := int(info.Duration) / 60
		s := int(info.Duration) % 60
		fmt.Printf("Длительность: %d:%02d\n", m, s)
	}
	if len(info.Entries) > 0 {
		fmt.Printf("Элементов плейлиста: %d\n", len(info.Entries))
	}
}

func printFormats(formats []model.Format) {
	fs := make([]model.Format, len(formats))
	copy(fs, formats)
	sort.Slice(fs, func(i, j int) bool { return fs[i].Quality > fs[j].Quality })
	fmt.Printf("\n%-10s %-8s %-10s %-14s %-12s %s\n", "format", "ext", "res", "codecs", "size", "note")
	for _, f := range fs {
		res := "-"
		if f.HasVideo {
			res = strconv.Itoa(f.Height) + "p"
			if f.FPS > 0 {
				res += fmt.Sprintf("@%.0f", f.FPS)
			}
		} else {
			res = "audio"
		}
		size := "-"
		if f.Filesize > 0 {
			size = downloader.HumanSize(f.Filesize)
		}
		codecs := f.VCodec + "+" + f.ACodec
		note := ""
		if f.IsAdaptive {
			note = "adaptive"
		}
		fmt.Printf("%-10s %-8s %-10s %-14s %-12s %s\n", f.ID, f.Ext, res, codecs, size, note)
	}
}

func pickFormat(info *model.VideoInfo, sel string) (*model.Format, error) {
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("нет доступных форматов")
	}
	if sel == "" || sel == "best" {
		var best *model.Format
		for i := range info.Formats {
			if best == nil || info.Formats[i].Quality > best.Quality {
				best = &info.Formats[i]
			}
		}
		return best, nil
	}
	if sel == "worst" {
		var w *model.Format
		for i := range info.Formats {
			if w == nil || info.Formats[i].Quality < w.Quality {
				w = &info.Formats[i]
			}
		}
		return w, nil
	}
	// по format_id
	for i := range info.Formats {
		if info.Formats[i].ID == sel {
			return &info.Formats[i], nil
		}
	}
	return nil, fmt.Errorf("формат %q не найден (см. -F)", sel)
}

func renderOutput(o *options, info *model.VideoInfo, f *model.Format) string {
	name := o.Output
	if name == "" {
		name = "%(title)s [%(id)s].%(ext)s"
	}
	r := strings.NewReplacer(
		"%(title)s", downloader.SanitizeFileName(info.Title),
		"%(id)s", downloader.SanitizeFileName(info.ID),
		"%(ext)s", f.Ext,
	)
	out := r.Replace(name)
	if filepath.Ext(out) == "" {
		out += "." + f.Ext
	}
	return out
}

func download(ctx context.Context, info *model.VideoInfo, dl *downloader.Downloader, o *options) error {
	f, err := pickFormat(info, o.Format)
	if err != nil {
		return err
	}
	dest := renderOutput(o, info, f)
	if !o.Silent {
		fmt.Printf("[скачивание] формат %s (%s) → %s\n", f.ID, f.Label, dest)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil && filepath.Dir(dest) != "." {
		return err
	}
	progress := downloader.PrintProgress
	if o.Silent {
		progress = nil
	}
	size, err := dl.Download(f.URL, dest, nil, progress)
	if err != nil {
		return err
	}
	if !o.Silent {
		fmt.Println()
		downloader.FinishProgress(dest, size)
	}
	return nil
}
