package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func printMenu() string {
	return fmt.Sprintln("[0] - AlbumArtist\n[1] - Artist\n[2] - Title\n[3] - Album\n[4] - TrackTotal\n[5] - TrackNumber\n[6] - Year\n[7] - Artwork\n[?] - list\n[n, next] - следующее\n[s, stop] - завершить интерактивный выбор")
}

func expandHomePath(path string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	path = filepath.Join(home, path[2:])

	return path, nil
}

func changeMusicDir(scanner *bufio.Scanner, musicDir string) (string, error) {
	fmt.Printf("введите путь до папки, в которой хранится музыка или файлы с музыкой\nпуть по дефолту [%s]: ", musicDir)

	if ok := scanner.Scan(); !ok {
		return "", inpErr
	}

	path := scanner.Text()
	if path == "" {
		fmt.Printf("введенный путь пуст. выбрана дефолтная папка: [%s]\n\n", musicDir)
		return musicDir, nil
	}

	var err error

	if strings.HasPrefix(path, "~/") {
		path, err = expandHomePath(path)
		if err != nil {
			return "", err
		}
	}

	info, err := os.Stat(path)
	if err == nil && info.IsDir() {
		musicDir = path
		fmt.Printf("выбрана папка: [%s]\n\n", musicDir)
	} else {
		return "", invalidPath
	}

	return musicDir, nil
}

func (m *Metadata) Add(scanner *bufio.Scanner) error {
	fmt.Println(printMenu())

	retry := true
	for retry {
		fmt.Print("> ")
		if ok := scanner.Scan(); !ok {
			return inpErr
		}

		switch scanner.Text() {
		case "0":
			fmt.Print("введите AlbumArtist: ")
			if ok := scanner.Scan(); !ok {
				return inpErr
			}

			newAlbumArtist := scanner.Text()

			if newAlbumArtist == "" {
				fmt.Println("пустое значение. ничего не применилось")
			} else {
				m.AlbumArtist = newAlbumArtist
			}
		case "1":
			fmt.Print("введите Artist: ")
			if ok := scanner.Scan(); !ok {
				return inpErr
			}

			newArtist := scanner.Text()
			if newArtist == "" {
				fmt.Println("пустое значение. ничего не применилось")
			} else {
				m.Artist = newArtist
			}
		case "2":
			fmt.Print("введите Title: ")
			if ok := scanner.Scan(); !ok {
				return inpErr
			}

			newTitle := scanner.Text()
			if newTitle == "" {
				fmt.Println("пустое значение. ничего не применилось")
			} else {
				m.Title = newTitle
			}
		case "3":
			fmt.Print("введите Album: ")
			if ok := scanner.Scan(); !ok {
				return inpErr
			}

			newAlbum := scanner.Text()
			if newAlbum == "" {
				fmt.Println("пустое значение. ничего не применилось")
			} else {
				m.Album = newAlbum
			}
		case "4":
			fmt.Print("введите TrackTotal: ")
			if ok := scanner.Scan(); !ok {
				return inpErr
			}

			newTrackTotal, err := strconv.Atoi(scanner.Text())
			if err != nil {
				fmt.Printf("произошла ошибка: %s\n", err)
			} else {
				m.TrackTotal = newTrackTotal
			}
		case "5":
			fmt.Print("введите TrackNumber: ")
			if ok := scanner.Scan(); !ok {
				return inpErr
			}

			newTrackNumber, err := strconv.Atoi(scanner.Text())
			if err != nil {
				fmt.Printf("произошла ошибка: %s\n", err)
			} else {
				m.TrackNumber = newTrackNumber
			}
		case "6":
			fmt.Print("введите Year: ")
			if ok := scanner.Scan(); !ok {
				return inpErr
			}

			newYear, err := strconv.Atoi(scanner.Text())
			if err != nil {
				fmt.Printf("произошла ошибка: %s\n", err)
			} else {
				m.Year = newYear
			}
		case "7":
			fmt.Print("введите путь до нового Artwork: ")
			if ok := scanner.Scan(); !ok {
				return inpErr
			}

			newArtworkPath := scanner.Text()

			artwork, err := os.ReadFile(newArtworkPath)
			if err != nil {
				fmt.Printf("произошла ошибка: %s\n", err)
			} else {
				m.Artwork = artwork
			}
		case "?":
			fmt.Println(printMenu())
		case "n", "next":
			retry = false
		case "s", "stop":
			return stopInput
		}
	}

	return nil
}

func changeDefaults(
	scanner *bufio.Scanner,
	musicDir, sngsFname, origFname, metaFname *string,
	filesLimList, filesLimRename, filesLimMeta, maxDepth *int,
) error {
	fmt.Printf("директория с музыкой [%s]: ", *musicDir)
	if !scanner.Scan() {
		return scanner.Err()
	}
	if input := strings.TrimSpace(scanner.Text()); input != "" {
		if strings.HasPrefix(input, "~/") {
			var err error
			input, err = expandHomePath(input)
			if err != nil {
				return err
			}
		}
		*musicDir = input
	}

	fmt.Printf("имя файла со списком песен [%s]: ", *sngsFname)
	if !scanner.Scan() {
		return scanner.Err()
	}
	if input := strings.TrimSpace(scanner.Text()); input != "" {
		*sngsFname = input
	}

	fmt.Printf("имя файла с оригинальными названиями [%s]: ", *origFname)
	if !scanner.Scan() {
		return scanner.Err()
	}
	if input := strings.TrimSpace(scanner.Text()); input != "" {
		*origFname = input
	}

	fmt.Printf("имя файла с названиями из метаданных [%s]: ", *metaFname)
	if !scanner.Scan() {
		return scanner.Err()
	}
	if input := strings.TrimSpace(scanner.Text()); input != "" {
		*metaFname = input
	}

	if *advSettings {
		fmt.Printf("количество файлов на одну горутину при создании списка [%d]: ", *filesLimList)
		if !scanner.Scan() {
			return scanner.Err()
		}
		if input := strings.TrimSpace(scanner.Text()); input != "" {
			n, err := strconv.Atoi(input)
			if err != nil {
				return err
			}
			*filesLimList = n
		}

		fmt.Printf("количество файлов на одну горутину при проверке и переименовании [%d]: ", *filesLimRename)
		if !scanner.Scan() {
			return scanner.Err()
		}
		if input := strings.TrimSpace(scanner.Text()); input != "" {
			n, err := strconv.Atoi(input)
			if err != nil {
				return err
			}
			*filesLimRename = n
		}

		fmt.Printf("количество файлов на одну горутину при изменении метаданных [%d]: ", *filesLimMeta)
		if !scanner.Scan() {
			return scanner.Err()
		}
		if input := strings.TrimSpace(scanner.Text()); input != "" {
			n, err := strconv.Atoi(input)
			if err != nil {
				return err
			}
			*filesLimMeta = n
		}
	}

	fmt.Printf("максимальная глубина вложенности [%d]: ", *maxDepth)
	if !scanner.Scan() {
		return scanner.Err()
	}
	if input := strings.TrimSpace(scanner.Text()); input != "" {
		n, err := strconv.Atoi(input)
		if err != nil {
			return err
		}
		*maxDepth = n
	}

	fmt.Println()

	return nil
}
