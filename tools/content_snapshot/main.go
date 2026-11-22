// Command content_snapshot writes the content the server serves under
// /content (manifest, dictionaries, letters, levels, bots) to a directory.
// The mobile build bundles it, so the apps work offline from the first
// start.
package main

import (
	"flag"
	"log/slog"
	"os"

	"github.com/SoWieMarkus/schmubble/internal/content"
)

func main() {
	out := flag.String("out", "", "directory to write the snapshot to")
	flag.Parse()
	if *out == "" {
		slog.Error("-out is required")
		os.Exit(2)
	}
	if err := os.RemoveAll(*out); err != nil {
		slog.Error("clean output directory", "error", err)
		os.Exit(1)
	}
	if err := content.WriteSnapshot(*out); err != nil {
		slog.Error("write snapshot", "error", err)
		os.Exit(1)
	}
	slog.Info("wrote content snapshot", "dir", *out)
}
