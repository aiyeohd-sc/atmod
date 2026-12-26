package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

func checkDuplicates(needInp bool, fileName string, scanner *bufio.Scanner) (bool, error) {
	noDuplicates := true
	if needInp {
		inptScan, err := scanInput(scanner)
		if err != nil {
			return false, err
		}
		fileName = inptScan
	}

	if strings.HasPrefix(fileName, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return false, err
		}

		fileName = filepath.Join(home, fileName[2:])
	}

	file, err := os.Open(fileName)
	if err != nil {
		return false, err
	}

	defer file.Close()

	seen := make(map[string]bool)

	fileScanner := bufio.NewScanner(file)

	for fileScanner.Scan() {
		line := fileScanner.Text()

		if seen[line] {
			noDuplicates = false
			fmt.Println(line)
			continue
		}

		seen[line] = true
	}

	if err := fileScanner.Err(); err != nil {
		return false, err
	}

	if noDuplicates {
		fmt.Printf("в файле %s дубликатов нет\n", fileName)
	} else {
		fmt.Printf("в файле %s дубликаты есть\n", fileName)
	}

	return noDuplicates, nil
}

func scanInput(scanner *bufio.Scanner) (string, error) {
	fmt.Print("введите путь до файла, который хотите проверить на дубликаты\nпуть до файла: ")

	if ok := scanner.Scan(); !ok {
		return "", inpErr
	}

	text := scanner.Text()
	if text == "" {
		return "", emptyInput
	}

	return text, nil
}

func checkFileForRename(dirName, fileName, newFileName string) bool {
	if strings.EqualFold(newFileName, fileName) {
		return true
	}

	_, err := os.Lstat(filepath.Join(dirName, newFileName))

	return errors.Is(err, fs.ErrNotExist)
}

func checkBeforeRename(waitG *sync.WaitGroup, ctx context.Context, w *WorkerData, dirName string, skip, limit int) {
	defer waitG.Done()

	var buf1 bytes.Buffer
	var buf2 bytes.Buffer

	files, err := os.ReadDir(dirName)
	if err != nil {
		isCheckFailed.Store(true)
		fmt.Printf("ошибка при чтении директории [%s]\n%s\n", dirName, err)
		return
	}

	count := 0
	for _, file := range files {
		select {
		case <-ctx.Done():
			return
		default:
			ext := strings.ToLower(filepath.Ext(file.Name()))
			if isMusicFile(file, ext) {
				count++
				if count <= skip {
					continue
				}

				if count-skip == limit {
					break
				}

				if err := writeTwoNames(&buf1, &buf2, dirName, file.Name(), ext); err != nil {
					isCheckFailed.Store(false)
				}
			}
		}
	}
	if err := writeToFile(w.musicDir, origFname, &buf1); err != nil {
		fmt.Printf("ошибка при записи в файл %s\n%s", origFname, err)
		return
	}
	if err := writeToFile(w.musicDir, metaFname, &buf2); err != nil {
		fmt.Printf("ошибка при записи в файл %s\n%s", metaFname, err)
		return
	}
}

func isMusicFile(file fs.DirEntry, ext string) bool {
	if !file.IsDir() && (ext == ".mp3" || ext == ".m4a" || ext == ".flac") {
		return true
	}
	return false
}
