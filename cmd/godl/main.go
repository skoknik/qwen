// godl — загрузчик видео, переписывание yt-dlp на Go.
package main

import (
	"os"

	"github.com/godl/godl/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
