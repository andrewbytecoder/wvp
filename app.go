package main

import (
	"context"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

var mediaFilters = []runtime.FileFilter{
	{
		DisplayName: "Video",
		Pattern:     "*.mp4;*.webm;*.ogv;*.mkv;*.avi;*.mov;*.m4v;*.wmv;*.flv",
	},
	{
		DisplayName: "Audio",
		Pattern:     "*.mp3;*.wav;*.ogg;*.flac;*.m4a;*.aac;*.opus;*.wma",
	},
	{DisplayName: "All media", Pattern: "*.mp4;*.webm;*.mkv;*.avi;*.mov;*.mp3;*.wav;*.ogg;*.flac;*.m4a;*.aac"},
	{DisplayName: "All files", Pattern: "*"},
}

// OpenMediaFile shows a single-file dialog. Returns empty string if cancelled.
func (a *App) OpenMediaFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Open media",
		Filters: mediaFilters,
	})
}

// OpenMediaFiles shows a multi-select dialog. Returns nil/empty if cancelled.
func (a *App) OpenMediaFiles() ([]string, error) {
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Open files (playlist)",
		Filters: mediaFilters,
	})
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out, nil
}
