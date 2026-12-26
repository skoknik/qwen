// Package options — 1-to-1 аналог yt_dlp/options.py:
// парсер конфигурационных файлов (~/.config/godl/config, /etc/godl.conf)
// и разбиение строк аргументов в стиле shell (shlex).
package options

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// DefaultConfigPaths возвращает стандартные пути поиска конфигурационного файла godl.
func DefaultConfigPaths() []string {
	var paths []string
	if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
		paths = append(paths,
			filepath.Join(cfg, "godl", "config"),
			filepath.Join(cfg, "godl.conf"),
		)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		paths = append(paths, filepath.Join(home, ".godl.conf"))
	}
	return paths
}

// ParseConfigFile читает файл конфигурации в формате yt-dlp (по строкам, с поддержкой # комментариев и кавычек).
func ParseConfigFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var args []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		args = append(args, SplitShellArgs(line)...)
	}
	return args, sc.Err()
}

// SplitShellArgs разбивает строку конфигурации на аргументы с учётом одинарных/двойных кавычек и экранирования.
func SplitShellArgs(line string) []string {
	var out []string
	var cur strings.Builder
	var quote byte
	inToken := false

	for i := 0; i < len(line); i++ {
		c := line[i]
		if quote != 0 {
			if c == '\\' && quote == '"' && i+1 < len(line) {
				i++
				cur.WriteByte(line[i])
				continue
			}
			if c == quote {
				quote = 0
				continue
			}
			cur.WriteByte(c)
			continue
		}
		switch c {
		case '#':
			if !inToken {
				return out
			}
			cur.WriteByte(c)
		case '"', '\'':
			quote = c
			inToken = true
		case '\\':
			if i+1 < len(line) {
				i++
				cur.WriteByte(line[i])
				inToken = true
			}
		case ' ', '\t':
			if inToken {
				out = append(out, cur.String())
				cur.Reset()
				inToken = false
			}
		default:
			cur.WriteByte(c)
			inToken = true
		}
	}
	if inToken {
		out = append(out, cur.String())
	}
	return out
}
