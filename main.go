package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	flag "github.com/spf13/pflag"
)

const listHelpText = "[ОСНОВНОЙ РЕЖИМ] собирает названия музыкальных файлов в текстовый файл"
const renameHelpText = "[ОСНОВНОЙ РЕЖИМ] переименовывает музыкальные файлы по метаданным"
const changeHelpText = "[ОСНОВНОЙ РЕЖИМ] изменяет метаданные музыкальных файлов"

const printHelpText = "вывести метаданные в консоль вместо их изменения (только с --change-metadata)"
const interactiveHelpText = "задать настройки вручную, игнорируя default.json"
const normalizeHelpText = "нормализовать названия файлов или метаданные"
const yesHelpText = "автоматически подтверждать все запросы [y/N]"
const advHelpText = "включить в интерактивном вводе настройки для опытных пользователей"
const fileHelpText = "ввести путь до custom.json и получить из него данные для изменения метаданных"

var (
	isCheckFailed atomic.Bool

	printFlag     = flag.BoolP("print", "p", false, printHelpText)
	interactive   = flag.BoolP("interactive", "i", false, interactiveHelpText)
	listSongs     = flag.BoolP("list", "l", false, listHelpText)
	renameSongs   = flag.BoolP("rename", "r", false, renameHelpText)
	chMetadataFlg = flag.BoolP("change-metadata", "c", false, changeHelpText)
	normalize     = flag.BoolP("normalize", "n", false, normalizeHelpText)
	yesFlag       = flag.BoolP("yes", "y", false, yesHelpText)
	advSettings   = flag.BoolP("advanced", "a", false, advHelpText)
	customFile    = flag.StringP("file", "f", "", fileHelpText)

	filesLimList   = 1000
	filesLimRename = 500
	filesLimMeta   = 250
	origFname      = "orig_song_names.txt"
	metaFname      = "meta_song_names.txt"
	sngsFname      = "song_names.txt"

	wg sync.WaitGroup
)

func runRenameSong(dirName, fileName, ext string) error {
	newFileName, err := generateMetadataSongName(dirName, fileName, *normalize)
	if err != nil {
		return err
	}

	newFileName += ext

	replaceOriginalName(dirName, fileName, newFileName, ext)

	return nil
}

func workWithDir(
	waitG *sync.WaitGroup,
	ctx context.Context,
	w *WorkerData,
	dirName string,
	skip, limit int,
) {
	defer waitG.Done()

	var buf bytes.Buffer

	files, err := os.ReadDir(dirName)
	if err != nil {
		fmt.Printf("не удалось прочитать данные из директории: [%s]\n%s\n", dirName, err)
		return
	}

	if *chMetadataFlg && w.tasks == nil {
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

				if count-skip > limit {
					break
				}

				if *listSongs {
					buf.WriteString(file.Name())
					buf.WriteByte('\n')
				} else if *renameSongs {
					if err := runRenameSong(dirName, file.Name(), ext); err != nil {
						fmt.Printf("не удалось прочитать метаданные файла %s\n%s\n", filepath.Join(dirName, file.Name()), err)
						continue
					}
				} else if *chMetadataFlg {
					if *normalize {
						if err := normalizeMetadata(dirName, file.Name()); err != nil {
							fmt.Printf("ошибка при нормализации метаданных файла %s!\n%s", filepath.Join(dirName, file.Name()), err)
							continue
						}
					}

					for i := range w.tasks.Tasks {
						task := &w.tasks.Tasks[i]

						if err := changeMetadata(dirName, file.Name(), &task.Search, &task.Change, *printFlag); err != nil {
							fmt.Printf("ошибка при изменении метаданных файла %s\n%s", filepath.Join(dirName, file.Name()), err)
							continue
						}
					}
				}
			}
		}
	}
	if *listSongs {
		if err := writeToFile(w.musicDir, sngsFname, &buf); err != nil {
			fmt.Printf("ошибка при записи в файл %s\n%s", sngsFname, err)
			return
		}
	}
}

func addTask(scanner *bufio.Scanner, tasks *Tasks) error {
	retry := true
	for retry {
		var pair Pair
		fmt.Println("вводите данные для изменения/чтения метаданных.")
		fmt.Println("выберите, по каким полям метаданных будут искаться песни для совпадения")
		if err := pair.Search.Add(scanner); err != nil {
			return err
		}

		if !*printFlag {
			fmt.Println()
			fmt.Println("выберите, какие поля изменятся, и введите данные для изменения")
			if err := pair.Change.Add(scanner); err != nil {
				return err
			}
		}
		fmt.Println("ввод структуры закончен")
		tasks.Tasks = append(tasks.Tasks, pair)
	}

	return nil
}

func findDirs(root string, maxDepth int) (map[string]int, error) {
	dirs := make(map[string]int)

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		depth := 0
		if rel != "." {
			depth = strings.Count(rel, string(os.PathSeparator)) + 1
		}

		if depth > int(maxDepth) {
			fmt.Printf("директория %s не будет учитываться. слишком большой уровень вложенности\n", path)
			return filepath.SkipDir
		}

		files, err := os.ReadDir(path)
		if err != nil {
			return err
		}

		count := 0
		for _, file := range files {
			if isMusicFile(file, strings.ToLower(filepath.Ext(file.Name()))) {
				count++
			}
		}

		dirs[path] = count
		return nil
	})

	return dirs, err
}

func runGoroutines(
	fn func(*sync.WaitGroup, context.Context, *WorkerData, string, int, int),
	dirs map[string]int,
	limit int,
	wd *WorkerData,
) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	for dir, count := range dirs {
		if count == 0 {
			continue
		}

		countGoroutines := (count + limit - 1) / limit
		filesPerGoroutine := (count + countGoroutines - 1) / countGoroutines

		skip := 0
		for i := range countGoroutines {
			skip = i * filesPerGoroutine
			wg.Add(1)
			go fn(&wg, ctx, wd, dir, skip, filesPerGoroutine)
		}
	}

	wg.Wait()

	ctxErr := ctx.Err()
	stop()

	if ctxErr != nil {
		return ctxErr
	}

	return nil
}

func (d *Defaults) Apply(
	musicDir, origFname, metaFname, sngsFname *string,
	filesLimList, filesLimRename, filesLimMeta, maxDepth *int,
) {
	if d.MusicDir != "" {
		*musicDir = d.MusicDir
	}
	if d.OrigFname != "" {
		*origFname = d.OrigFname
	}
	if d.MetaFname != "" {
		*metaFname = d.MetaFname
	}
	if d.SngsFname != "" {
		*sngsFname = d.SngsFname
	}
	if d.GrtnsList != 0 {
		*filesLimList = d.GrtnsList
	}
	if d.GrtnsCheck != 0 {
		*filesLimRename = d.GrtnsCheck
	}
	if d.GrtnsMeta != 0 {
		*filesLimMeta = d.GrtnsMeta
	}
	if d.MaxDepth != 0 {
		*maxDepth = d.MaxDepth
	}
	if d.NotNrmlze != nil {
		dontNormalizeArtists = d.NotNrmlze
	}
}

func main() {
	var (
		cfg      Defaults
		cfgPath  string
		musicDir string
		tasks    Tasks
		maxDepth = 10
	)

	scanner := bufio.NewScanner(os.Stdin)

	flag.Parse()

	if !*listSongs && !*renameSongs && !*chMetadataFlg {
		fmt.Println("для работы программы запустите ее с 1 из этих флагов: --list, --change-metadata, --rename")
		os.Exit(1)
	} else if *listSongs && *renameSongs {
		fmt.Println("для корректной работы программы, запускайте ее только с 1 из флагов: --list, --change-metadata, --rename")
		os.Exit(1)
	} else if *listSongs && *chMetadataFlg {
		fmt.Println("для корректной работы программы, запускайте ее только с 1 из флагов: --list, --change-metadata, --rename")
		os.Exit(1)
	} else if *renameSongs && *chMetadataFlg {
		fmt.Println("для корректной работы программы, запускайте ее только с 1 из флагов: --list, --change-metadata, --rename")
		os.Exit(1)
	} else if *chMetadataFlg && !*interactive && *customFile == "" {
		fmt.Println("для изменения метаданных либо введите их интерактивно (-i, --interactive) либо задайте путь до custom.json (-f, --file)")
		os.Exit(1)
	}

	if *interactive {
		err := changeDefaults(
			scanner,
			&musicDir,
			&sngsFname,
			&origFname,
			&metaFname,
			&filesLimList,
			&filesLimRename,
			&filesLimMeta,
			&maxDepth,
		)
		if err != nil {
			fmt.Printf("не удалось поменять дефолтные значения\n%s\n", err)
			os.Exit(1)
		}
	} else {
		if runtime.GOOS == "linux" {
			if _, err := os.Stat("/usr/share/atmod/default.json"); err == nil {
				cfgPath = "/usr/share/atmod"
			}
		}

		UserConfigDir, err := os.UserConfigDir()
		if err != nil {
			fmt.Printf("не удалось получить дефолтную пользовательскую директорию\n%s\n", err)
			os.Exit(1)
		}

		if _, err := os.Stat(filepath.Join(UserConfigDir, "atmod", "default.json")); err == nil {
			cfgPath = filepath.Join(UserConfigDir, "atmod")
		}

		if cfgPath == "" {
			fmt.Printf("не удалось найти пользовательский конфиг. поиск велся по пути [%s]\nесли там нет файла default.json - положите его туда\n", filepath.Join(UserConfigDir, "atmod"))
			os.Exit(1)
		}

		if err := cfg.Parse(cfgPath); err != nil {
			fmt.Printf("ошибка парсинга конфига: %s\n", err)
			os.Exit(1)
		}

		cfg.Apply(
			&musicDir, &origFname, &metaFname, &sngsFname,
			&filesLimList, &filesLimRename, &filesLimMeta, &maxDepth,
		)
	}

	if *customFile != "" && *chMetadataFlg {
		if err := tasks.Parse(*customFile); err != nil {
			fmt.Printf("ошибка при чтении конфигурационного файла: %s\n", err)
			os.Exit(1)
		}
	}

	wd := WorkerData{
		musicDir: musicDir,
		tasks:    &tasks,
	}

	if *listSongs {
		if err := os.WriteFile(filepath.Join(musicDir, sngsFname), nil, 0644); err != nil {
			fmt.Printf("не удалось создать файл [%s]\n%s", sngsFname, err)
			os.Exit(1)
		}
	} else if *renameSongs {
		if err := os.WriteFile(filepath.Join(musicDir, origFname), nil, 0644); err != nil {
			fmt.Printf("не удалось создать файл [%s]\n%s", origFname, err)
			os.Exit(1)
		}
		if err := os.WriteFile(filepath.Join(musicDir, metaFname), nil, 0644); err != nil {
			fmt.Printf("не удалось создать файл [%s]\n%s", metaFname, err)
			os.Exit(1)
		}

		isCheckFailed.Store(false)
	} else if *chMetadataFlg && *interactive {
		var err error
		for err == nil {
			if err = addTask(scanner, &tasks); err != nil {
				if !errors.Is(err, stopInput) {
					fmt.Printf("не удалось выбрать изменения в метаданных\n%s", err)
					os.Exit(1)
				}
			}
		}

		if !*yesFlag && !*printFlag {
			fmt.Print("вы точно хотите поменять метаданные файлов? [y/N]: ")

			if !scanner.Scan() || strings.TrimSpace(scanner.Text()) != "y" {
				fmt.Println("отмена изменений метаданных")
			}
		}
	}

	fmt.Println("идет обход директорий...")

	dirs, err := findDirs(musicDir, maxDepth)
	if err != nil {
		fmt.Printf("не удалось получить список директорий\n%s", err)
		os.Exit(1)
	}

	if *renameSongs {
		fmt.Println("идет проверка перед переименованием...")

		if err := runGoroutines(checkBeforeRename, dirs, filesLimRename, &wd); err != nil {
			if errors.Is(err, context.Canceled) {
				fmt.Println("\nпроверка прервана пользователем")
				os.Exit(130)
			}

			fmt.Printf("проверка перед переименованием завершилась неуспешно\n%s", err)
			os.Exit(1)
		}

		if isCheckFailed.Load() {
			fmt.Printf("нет возможности безопасно переименовать все файлы. разрешите конфликты вручную")
			os.Exit(1)
		}

		ok, err := checkDuplicates(false, filepath.Join(musicDir, origFname), scanner)
		if err != nil {
			fmt.Printf("ошибка при проверке дубликатов в %s\n%s\n", filepath.Join(musicDir, origFname), err)
			os.Exit(1)
		}
		if !ok {
			fmt.Printf("есть дубликаты в %s", filepath.Join(musicDir, origFname))
			os.Exit(1)
		}

		ok, err = checkDuplicates(false, filepath.Join(musicDir, metaFname), scanner)
		if err != nil {
			fmt.Printf("ошибка при проверке дубликатов в %s\n%s\n", filepath.Join(musicDir, metaFname), err)
			os.Exit(1)
		}
		if !ok {
			fmt.Printf("есть дубликаты в %s", filepath.Join(musicDir, metaFname))
			os.Exit(1)
		}

		if *interactive || (!*yesFlag && !*interactive) {
			fmt.Print("вы точно хотите переименовать названия файлов? [y/N]: ")

			if !scanner.Scan() || strings.TrimSpace(scanner.Text()) != "y" {
				fmt.Println("переименование отменено")
				return
			}
		}
	}

	fmt.Println("программа начала основную работу")
	timeStart := time.Now()
	defer func() {
		fmt.Printf("время основной работы: %v\n", time.Since(timeStart))
	}()

	var filesLim int

	if *listSongs {
		filesLim = filesLimList
	} else if *renameSongs {
		filesLim = filesLimRename
	} else if *chMetadataFlg {
		filesLim = filesLimMeta
	}

	err = runGoroutines(workWithDir, dirs, filesLim, &wd)

	if err != nil {
		if errors.Is(err, context.Canceled) {
			fmt.Println("\nоперация прервана пользователем")
		}
	}
}
