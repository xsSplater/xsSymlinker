package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

//go:embed lang/messages.json
//go:embed assets/buttons/*.png
var langFS embed.FS

// Хелпер для загрузки иконок
func loadIcon(name string) fyne.Resource {
	// Если положите картинки в assets/buttons/, измените путь на "assets/buttons/"+name
	data, err := langFS.ReadFile("assets/buttons/" + name)
	if err != nil {
		return theme.FolderIcon() // Возвращаем дефолтную иконку, если файл не найден
	}
	return fyne.NewStaticResource(name, data)
}

var translations map[string]map[string]string
var currentLang string

var (
	sourceLabel *widget.Label
	destLabel   *widget.Label
	btnCreate   *widget.Button
	btnCancel   *widget.Button
	sourceEntry *widget.Entry
	destEntry   *widget.Entry
	langSelect  *widget.Select
)

// AccentColor
var AccentColor = color.NRGBA{R: 77, G: 155, B: 0, A: 222}

type SymlinkerTheme struct{}

func (t SymlinkerTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary, theme.ColorNameFocus, theme.ColorNameInputBorder:
		return AccentColor
	case theme.ColorNameSelection:
		// Тёмно-серый фон выделения в списках
		return color.NRGBA{R: 66, G: 66, B: 66, A: 155}
	case theme.ColorNameForegroundOnPrimary:
		// Чёрный текст на акцентных кнопках
		return color.White
	case theme.ColorNameError:
		// Насыщенный красный для кнопки выхода
		return color.NRGBA{R: 200, G: 40, B: 40, A: 155}
	case theme.ColorNameForegroundOnError:
		// Белый текст на красной кнопке
		return color.White
	}
	return theme.DefaultTheme().Color(name, theme.VariantDark)
}

func (t SymlinkerTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t SymlinkerTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t SymlinkerTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}

func msg(key string, args ...interface{}) string {
	if translations == nil {
		return key
	}
	if langMap, ok := translations[key]; ok {
		if text, ok := langMap[currentLang]; ok && text != "" {
			if len(args) > 0 {
				return fmt.Sprintf(text, args...)
			}
			return text
		}
		if text, ok := langMap["en"]; ok && text != "" {
			if len(args) > 0 {
				return fmt.Sprintf(text, args...)
			}
			return text
		}
	}
	return key
}

func loadTranslations() {
	data, err := langFS.ReadFile("lang/messages.json")
	if err != nil {
		translations = make(map[string]map[string]string)
		return
	}
	json.Unmarshal(data, &translations)
}

func detectLanguage() {
	lang := ""
	for _, env := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(env); v != "" {
			lang = v
			break
		}
	}
	if strings.HasPrefix(strings.ToLower(lang), "ru") {
		currentLang = "ru"
	} else {
		currentLang = "en"
	}
}

var updatingLang bool

func updateTexts() {
	sourceLabel.SetText(msg("lbl_source"))
	destLabel.SetText(msg("lbl_dest"))
	sourceEntry.SetPlaceHolder(msg("ph_source"))
	destEntry.SetPlaceHolder(msg("ph_dest"))
	btnCreate.SetText(msg("btn_create"))
	btnCancel.SetText(msg("btn_exit"))

	langSelect.Options = []string{"English", "Русский"}
	updatingLang = true
	if currentLang == "ru" {
		langSelect.SetSelected("Русский")
	} else {
		langSelect.SetSelected("English")
	}
	updatingLang = false
}

func main() {
	loadTranslations()
	detectLanguage()

	myApp := app.NewWithID("com.xssplater.xssymlinker")
	myApp.Settings().SetTheme(SymlinkerTheme{})

	win := myApp.NewWindow(msg("app_title"))
	win.Resize(fyne.NewSize(850, 220))

	// --- Загружаем иконки ---
	iconRepo := loadIcon("repo.png")
	iconDiscord := loadIcon("discord.png")
	iconSymlink := loadIcon("symlink.png")
	iconExit := loadIcon("exit.png")
	iconLang := loadIcon("language.png")

	// --- Кнопки-ссылки ---
	githubBtn := widget.NewButtonWithIcon("GitHub", iconRepo, func() {
		u, _ := url.Parse("https://github.com/xsSplater/xsSymlinker")
		myApp.OpenURL(u)
	})
	githubBtn.Importance = widget.LowImportance // Делает кнопку плоской

	discordBtn := widget.NewButtonWithIcon("Discord", iconDiscord, func() {
		u, _ := url.Parse("https://discord.gg/5uGcfZTscy")
		myApp.OpenURL(u)
	})
	discordBtn.Importance = widget.LowImportance

	// Вертикальный разделитель (тонкий прямоугольник)
	vSep := canvas.NewRectangle(color.NRGBA{R: 100, G: 100, B: 100, A: 255})
	vSep.SetMinSize(fyne.NewSize(1, 24))

	linksRow := container.NewHBox(
		githubBtn,
		container.NewCenter(vSep), // Центрируем разделитель по высоте
		discordBtn,
	)

	// --- Инициализация остальных виджетов ---
	sourceEntry = widget.NewEntry()
	sourceEntry.SetPlaceHolder(msg("ph_source"))

	destEntry = widget.NewEntry()
	destEntry.SetPlaceHolder(msg("ph_dest"))

	// Загружаем иконку папки (добавьте её в блок загрузки иконок)
	iconFolder := loadIcon("folder_open.png")

	// --- Обзор источника ---
	btnSource := widget.NewButtonWithIcon("", iconFolder, func() {
		oldSize := win.Canvas().Size()
		win.Resize(fyne.NewSize(900, 700))

		fd := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if err == nil && uri != nil {
				sourceEntry.SetText(uri.Path())
			}
			win.Resize(oldSize)
		}, win)
		fd.Resize(fyne.NewSize(900, 700))
		fd.Show()
	})

	// --- Обзор назначения ---
	btnDest := widget.NewButtonWithIcon("", iconFolder, func() {
		oldSize := win.Canvas().Size()
		win.Resize(fyne.NewSize(900, 700))

		fd := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if err == nil && uri != nil {
				base := filepath.Base(strings.TrimSpace(sourceEntry.Text))
				if base == "." || base == "/" || base == "" {
					destEntry.SetText(uri.Path())
				} else {
					destEntry.SetText(filepath.Join(uri.Path(), base))
				}
			}
			win.Resize(oldSize)
		}, win)
		fd.Resize(fyne.NewSize(900, 700))
		fd.Show()
	})

	sourceLabel = widget.NewLabel(msg("lbl_source"))
	destLabel = widget.NewLabel(msg("lbl_dest"))

	langSelect = widget.NewSelect([]string{"English", "Русский"}, func(value string) {
		if updatingLang {
			return
		}
		if value == "Русский" {
			currentLang = "ru"
		} else {
			currentLang = "en"
		}
		updateTexts()
		win.SetTitle(msg("app_title"))
	})

	// Создаём контейнеры для полей ввода + кнопок «Обзор»
	sourceBox := container.NewBorder(nil, nil, nil, btnSource, sourceEntry)
	destBox := container.NewBorder(nil, nil, nil, btnDest, destEntry)

	// Используем FormLayout для выравнивания левой колонки (меток) по ширине
	formLayout := container.New(layout.NewFormLayout(),
		sourceLabel, sourceBox,
		destLabel, destBox,
	)

	btnCreate = widget.NewButtonWithIcon(msg("btn_create"), iconSymlink, func() {
		createSymlink(sourceEntry.Text, destEntry.Text, win)
	})
	btnCreate.Importance = widget.HighImportance

	btnCancel = widget.NewButtonWithIcon(msg("btn_exit"), iconExit, func() {
		win.Close()
	})
	btnCancel.Importance = widget.DangerImportance

	actionsRow := container.NewHBox(btnCreate, layout.NewSpacer(), btnCancel)

	topRow := container.NewHBox(
		widget.NewIcon(iconLang), // Иконка вместо надписи "Язык:"
		langSelect,
	)

	content := container.NewVBox(
		container.NewHBox(linksRow, layout.NewSpacer(), topRow), // Кнопки ссылок слева, язык справа
		widget.NewSeparator(),
		formLayout,
		widget.NewLabel(""),
		actionsRow,
	)

	win.SetContent(container.NewPadded(content))
	updateTexts()

	win.SetOnDropped(func(pos fyne.Position, uris []fyne.URI) {
		if len(uris) == 0 {
			return
		}
		path := uris[0].Path()
		if strings.TrimSpace(sourceEntry.Text) == "" {
			sourceEntry.SetText(path)
			return
		}
		if strings.TrimSpace(destEntry.Text) == "" {
			base := filepath.Base(strings.TrimSpace(sourceEntry.Text))
			if base == "." || base == "/" || base == "" {
				destEntry.SetText(path)
			} else {
				destEntry.SetText(filepath.Join(filepath.Dir(path), base))
			}
			return
		}
		destEntry.SetText(path)
	})

	sourceEntry.OnSubmitted = func(_ string) { destEntry.FocusGained() }
	destEntry.OnSubmitted = func(_ string) { createSymlink(sourceEntry.Text, destEntry.Text, win) }

	win.ShowAndRun()
}

func createSymlink(source, dest string, win fyne.Window) {
	source = strings.TrimSpace(source)
	dest = strings.TrimSpace(dest)

	if source == "" || dest == "" {
		dialog.ShowError(errors.New(msg("err_both_paths")), win)
		return
	}

	if _, err := os.Stat(source); os.IsNotExist(err) {
		dialog.ShowError(errors.New(msg("err_source_not_exist", source)), win)
		return
	}

	if info, err := os.Stat(dest); err == nil && info.IsDir() {
		base := filepath.Base(source)
		if base == "." || base == string(filepath.Separator) || base == "" {
			dialog.ShowError(errors.New("cannot derive symlink name from source path"), win)
			return
		}
		dest = filepath.Join(dest, base)
	}

	absSource, errS := filepath.Abs(source)
	absDest, errD := filepath.Abs(dest)
	if errS == nil && errD == nil && absSource == absDest {
		dialog.ShowError(errors.New("source and destination are the same"), win)
		return
	}

	if info, err := os.Lstat(dest); err == nil {
		if info.IsDir() {
			dialog.ShowConfirm(
				msg("confirm_replace_title"),
				msg("confirm_replace_msg", dest),
				func(ok bool) {
					if !ok {
						return
					}

					// Отправляем старую папку в корзину
					if err := moveToTrash(dest); err != nil {
						dialog.ShowError(errors.New(msg("err_trash_failed", err)), win)
						return
					}

					// После успешного удаления создаем симлинк
					doCreateSymlink(source, dest, win)
				},
				win,
			)
			return
		}
	}

	doCreateSymlink(source, dest, win)
}

func doCreateSymlink(source, dest string, win fyne.Window) {
	destDir := filepath.Dir(dest)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		dialog.ShowError(errors.New(msg("err_create_dest_dir", err)), win)
		return
	}

	err := os.Symlink(source, dest)
	if err != nil {
		var errMsg string
		if errors.Is(err, fs.ErrPermission) {
			errMsg = msg("err_create_symlink", err) + msg("err_symlink_win_hint")
		} else {
			errMsg = msg("err_create_symlink", err)
		}
		dialog.ShowError(errors.New(errMsg), win)
		return
	}

	dialog.ShowInformation(msg("success_title"), msg("success_msg", source, dest), win)
}
