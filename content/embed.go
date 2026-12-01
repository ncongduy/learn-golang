package content

import "embed"

//go:embed */chapter.json */testdata
var files embed.FS

// Load returns the chapters built into the game.
func Load() (Book, error) {
	return LoadFS(files)
}
