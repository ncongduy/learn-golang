package web

import (
	"io/fs"
	"testing"
)

func TestWebFSHasShell(t *testing.T) {
	for _, name := range []string{"index.html", "style.css", "js/app.js", "js/api.js"} {
		if _, err := fs.Stat(FS(), name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
