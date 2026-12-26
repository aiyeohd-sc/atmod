package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

func (d *Defaults) Parse(path string) error {
	var err error
	if strings.HasPrefix(path, "~/") {
		path, err = expandHomePath(path)
		if err != nil {
			return err
		}
	}

	file, err := os.ReadFile(filepath.Join(path, "default.json"))
	if err != nil {
		return err
	}

	err = json.Unmarshal(file, d)
	if err != nil {
		return err
	}

	if strings.HasPrefix(d.MusicDir, "~/") {
		path, err = expandHomePath(d.MusicDir)
		if err != nil {
			return err
		}
		d.MusicDir = path
	}

	return nil
}

func (t *Tasks) Parse(path string) error {
	var err error
	if strings.HasPrefix(path, "~/") {
		path, err = expandHomePath(path)
		if err != nil {
			return err
		}
	}

	file, err := os.ReadFile(filepath.Join(path, "custom.json"))
	if err != nil {
		return err
	}

	err = json.Unmarshal(file, &t)
	if err != nil {
		return err
	}

	for i := range t.Tasks {
		if t.Tasks[i].Change.ArtworkPath != "" {
			artwork, err := os.ReadFile(t.Tasks[i].Change.ArtworkPath)
			if err != nil {
				return err
			}

			t.Tasks[i].Change.Artwork = artwork
		}
	}

	return nil
}
