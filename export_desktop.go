//go:build !js

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/amken3d/immygo/ui"
	"github.com/ncruces/zenity"
)

// webBuild reports whether Pingo is running in a browser. See export_web.go.
const webBuild = false

// lastExportDir remembers the last directory the user exported to.
var lastExportDir = defaultExportDir()

func defaultExportDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return home
}

// saveExport opens a native save-file dialog with the given default filename
// and file type filter, then writes the content to the chosen path.
func saveExport(defaultName, filterName, filterPattern, content string) {
	go func() {
		path, err := zenity.SelectFileSave(
			zenity.Title("Export Pin Configuration"),
			zenity.Filename(filepath.Join(lastExportDir, defaultName)),
			zenity.FileFilter{Name: filterName, Patterns: []string{filterPattern}},
			zenity.ConfirmOverwrite(),
		)
		if err != nil || path == "" {
			return
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			exportStatus.Set("Error: " + err.Error())
			return
		}
		// lastExportDir is a plain variable read on the UI goroutine.
		// Since ImmyGo v0.1.7, hand such writes back with ui.Post so
		// they happen on the UI goroutine (no data race) and redraw.
		dir := filepath.Dir(path)
		ui.Post(func() { lastExportDir = dir })
		exportStatus.Set(fmt.Sprintf("Exported to %s", path))
	}()
}
