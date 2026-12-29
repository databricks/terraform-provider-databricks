package replay_test

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
)

// TestResourcesFolderHasNoFiles fails when a file is in qa/replay/resources/. The replay
// journeys of a resource are in products/<name>/replay/. No test package reads the old
// folder, so a journey that a change adds there would never run.
func TestResourcesFolderHasNoFiles(t *testing.T) {
	var files []string
	err := filepath.WalkDir("resources", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("WalkDir(%q): %v", "resources", err)
	}
	if len(files) > 0 {
		t.Fatalf("files in qa/replay/resources/ = %v, want none: put a journey in products/<name>/replay/testdata/", files)
	}
}
