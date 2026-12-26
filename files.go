package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"

	"github.com/simonhull/audiometa"
)

var mutex sync.Mutex
var dontNormalizeArtists []string

func sanitizeFileName(name string) string {
	replacer := strings.NewReplacer(
		"/", "-",
		"\x00", "",
		"\n", " ",
		"\r", " ",
		"\"", "",
		"*", " ",
		":", "",
		"<", " ",
		">", " ",
		"?", "",
		"\\", "-",
		"|", "-",
	)

	return replacer.Replace(name)
}

func normalizeArtist(name string) string {
	for _, entry := range dontNormalizeArtists {
		if strings.EqualFold(name, entry) {
			return name
		}
	}

	var builder strings.Builder

	builder.Grow(len(name))

	capitalizeNext := true

	for _, r := range name {
		if unicode.IsSpace(r) {
			builder.WriteRune(r)
			capitalizeNext = true
			continue
		} else if r == '.' {
			builder.WriteRune(r)
			capitalizeNext = true
			continue
		}
		if capitalizeNext {
			builder.WriteRune(unicode.ToUpper(r))
			capitalizeNext = false
		} else {
			builder.WriteRune(unicode.ToLower(r))
		}
	}

	return builder.String()
}

func replaceOriginalName(dirName, fileName, newFileName, ext string) {
	if newFileName != fileName && !strings.EqualFold(newFileName, fileName) {
		if err := os.Rename(
			filepath.Join(dirName, fileName),
			filepath.Join(dirName, newFileName),
		); err != nil {
			fmt.Printf("не удалось переименовать файл %s\n%s\n", fileName, err)
		}
	} else if newFileName != fileName && strings.EqualFold(newFileName, fileName) {
		if err := os.Rename(
			filepath.Join(dirName, fileName),
			filepath.Join(dirName, "temp"),
		); err != nil {
			fmt.Printf("не удалось переименовать файл %s\n%s\n", fileName, err)
			return
		}
		if err := os.Rename(
			filepath.Join(dirName, "temp"),
			filepath.Join(dirName, newFileName),
		); err != nil {
			fmt.Printf("не удалось переименовать файл %s\n%s\n", fileName, err)
		}
	}
}

func normalizeMetadata(dirName, fileName string) error {
	path := filepath.Join(dirName, fileName)

	return audiometa.Write(path, func(f *audiometa.File) error {
		normalizedArtist := normalizeArtist(f.Tags.Artist)
		normalizedAlbumArtist := normalizeArtist(f.Tags.AlbumArtist)
		if normalizedArtist != f.Tags.Artist {
			f.Tags.Artist = normalizedArtist
		}
		if normalizedAlbumArtist != f.Tags.AlbumArtist {
			f.Tags.AlbumArtist = normalizedAlbumArtist
		}
		return nil
	})
}

func changeMetadata(dirName, fileName string, mSearch, mChange *Metadata, flag bool) error {
	path := filepath.Join(dirName, fileName)

	return audiometa.Write(path, func(f *audiometa.File) error {
		// checks
		if mSearch.AlbumArtist != "" && mSearch.AlbumArtist != f.Tags.AlbumArtist {
			return nil
		}
		if mSearch.Artist != "" && mSearch.Artist != f.Tags.Artist {
			return nil
		}
		if mSearch.Title != "" && mSearch.Title != f.Tags.Title {
			return nil
		}
		if mSearch.Album != "" && mSearch.Album != f.Tags.Album {
			return nil
		}
		if mSearch.TrackTotal != 0 && mSearch.TrackTotal != f.Tags.TrackTotal {
			return nil
		}
		if mSearch.TrackNumber != 0 && mSearch.TrackNumber != f.Tags.TrackNumber {
			return nil
		}
		if mSearch.Year != 0 && mSearch.Year != f.Tags.Year {
			return nil
		}

		if flag {
			fmt.Printf("-----------------------------------\nAlbumArtist: %s\nArtist: %s\nTitle: %s\nAlbum: %s\nTrackTotal: %d\nTrackNumber: %d\nYear: %d\n", f.Tags.AlbumArtist, f.Tags.Artist, f.Tags.Title, f.Tags.Album, f.Tags.TrackTotal, f.Tags.TrackNumber, f.Tags.Year)
			return nil
		}

		// changes
		if mChange.AlbumArtist != "" && mChange.AlbumArtist != f.Tags.AlbumArtist {
			f.Tags.AlbumArtist = mChange.AlbumArtist
		}
		if mChange.Artist != "" && mChange.Artist != f.Tags.Artist {
			f.Tags.Artist = mChange.Artist
		}
		if mChange.Title != "" && mChange.Title != f.Tags.Title {
			f.Tags.Title = mChange.Title
		}
		if mChange.Album != "" && mChange.Album != f.Tags.Album {
			f.Tags.Album = mChange.Album
		}
		if mChange.TrackTotal != 0 && mChange.TrackTotal != f.Tags.TrackTotal {
			f.Tags.TrackTotal = mChange.TrackTotal
		}
		if mChange.TrackNumber != 0 && mChange.TrackNumber != f.Tags.TrackNumber {
			f.Tags.TrackNumber = mChange.TrackNumber
		}
		if mChange.Year != 0 && mChange.Year != f.Tags.Year {
			f.Tags.Year = mChange.Year
		}
		if mChange.Artwork != nil {
			return f.ReplaceArtwork(audiometa.Artwork{
				Data: mChange.Artwork,
				Type: audiometa.ArtworkFrontCover,
			})
		}

		return nil
	})
}

func generateMetadataSongName(dirName, fileName string, nrmliz bool) (string, error) {
	file, err := audiometa.Open(filepath.Join(dirName, fileName))
	if err != nil {
		return "", err
	}
	defer file.Close()

	songNumber := file.Tags.TrackNumber
	songAuthor := file.Tags.Artist
	if nrmliz {
		songAuthor = normalizeArtist(file.Tags.Artist)
	}
	songTitle := file.Tags.Title

	fileName = fmt.Sprintf("%02d. %s - %s", songNumber, songAuthor, songTitle)
	fileName = sanitizeFileName(fileName)
	return fileName, nil
}

func writeTwoNames(buf1, buf2 *bytes.Buffer, dirName, fileName, ext string) error {
	metaFileName, err := generateMetadataSongName(dirName, fileName, *normalize)
	if err != nil {
		return err
	}

	metaFileName = filepath.Join(dirName, metaFileName) + ext
	origFileName := filepath.Join(dirName, fileName)

	buf1.WriteString(origFileName)
	buf1.WriteByte('\n')

	buf2.WriteString(metaFileName)
	buf2.WriteByte('\n')

	if ok := checkFileForRename(dirName, fileName, metaFileName); !ok {
		return fmt.Errorf("файл %s не может быть переименован в %s, в папке %s\n", fileName, metaFileName, dirName)
	}

	return nil
}

func writeToFile(musicDir, fileName string, buf *bytes.Buffer) error {
	if buf.Len() == 0 {
		return nil
	}

	mutex.Lock()
	defer mutex.Unlock()

	file, err := os.OpenFile(filepath.Join(musicDir, fileName), os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Write(buf.Bytes())
	if err != nil {
		return err
	}

	return nil
}
