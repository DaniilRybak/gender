package main

import (
	"fmt"
	"image/color"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"time"

	db "jetson-chick-sexing/internal/database"
	"jetson-chick-sexing/internal/export"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Константы стиля
const (
	PrimaryColor    = "#1565C0"
	BGColor         = "#F5F5F5"
	FontFamily      = "Sans"
	HeaderTextColor = "#FFFFFF"
)

// FyneApp управляет главным окном приложения
type FyneApp struct {
	app              fyne.App
	mainWin          fyne.Window
	screenMap        map[string]fyne.CanvasObject
	currentScreen    string
	currentSessionID int
	loadedImage      *canvas.Image
	videoContainer   *fyne.Container
	videoFrames      []*canvas.Image
	videoPlaying     bool
	videoTicker      *time.Ticker
	ai               *AIConnector
	demoRunning      bool
	demoStop         chan struct{}
	pushRunning      bool
	pushStop         chan struct{}
	refreshTicker    *time.Ticker
	localRunning     bool
	localStop        chan struct{}
}

// requireRole проверяет, что у текущего пользователя есть нужная роль.
func (f *FyneApp) requireRole(allowed ...string) bool {
	if CurrentUser == nil {
		dialog.ShowError(fmt.Errorf("необходимо войти"), f.mainWin)
		return false
	}
	for _, role := range allowed {
		if CurrentUser.Role == role {
			return true
		}
	}
	dialog.ShowError(fmt.Errorf("недостаточно прав (требуется: %v)", allowed), f.mainWin)
	return false
}

// NewFyneApp создаёт новое приложение Fyne
func NewFyneApp() *FyneApp {
	fyneApp := app.NewWithID("com.chickdb.app")
	fyneApp.Settings().SetTheme(NewCustomTheme())

	return &FyneApp{
		app:       fyneApp,
		screenMap: make(map[string]fyne.CanvasObject),
	}
}

// Run запускает приложение с экраном авторизации
func (f *FyneApp) Run() {
	f.mainWin = f.app.NewWindow("Определение пола цыплят на базе ИИ")
	f.mainWin.Resize(fyne.NewSize(1024, 768))
	f.mainWin.SetOnClosed(func() {
		if f.currentSessionID > 0 {
			Database.EndSession(f.currentSessionID)
		}
	})

	f.mainWin.SetContent(f.createAuthScreen())
	f.mainWin.ShowAndRun()
}

// createAuthScreen создаёт экран авторизации
func (f *FyneApp) createAuthScreen() fyne.CanvasObject {

	title := canvas.NewText("Определение пола цыплят на базе ИИ", color.White)
	title.TextSize = 24
	title.TextStyle.Bold = true

	usernameEntry := widget.NewEntry()
	usernameEntry.SetPlaceHolder("Имя пользователя")
	usernameEntry.Validator = func(s string) error {
		if len(s) == 0 {
			return fmt.Errorf("введите имя пользователя")
		}
		return nil
	}

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetPlaceHolder("Пароль")
	passwordEntry.Validator = func(s string) error {
		if len(s) == 0 {
			return fmt.Errorf("введите пароль")
		}
		return nil
	}

	// Кнопка входа
	loginBtn := widget.NewButton("Вход", func() {
		username := usernameEntry.Text
		password := passwordEntry.Text

		user, err := Database.GetUser(username, password)
		if err != nil {
			dialog.ShowError(err, f.mainWin)
			return
		}

		CurrentUser = user

		sessionID, err := Database.CreateSession(user.UserID)
		if err != nil {
			dialog.ShowError(fmt.Errorf("ошибка создания сессии: %w", err), f.mainWin)
			return
		}

		f.currentSessionID = sessionID
		log.Printf("Пользователь %s вошёл, сессия: %d", username, sessionID)
		_ = Database.LogAudit(&user.UserID, "login", fmt.Sprintf("role=%s", user.Role))

		f.showScreen("home")
	})

	authTitle := canvas.NewText("Авторизация", parseColor(HeaderTextColor))
	authTitle.TextSize = 20
	authTitle.TextStyle.Bold = true

	form := container.NewVBox(
		container.NewCenter(title),
		authTitle,
		widget.NewCard("", "", container.NewVBox(
			usernameEntry,
			passwordEntry,
			loginBtn,
		)),
	)

	infoLabel := canvas.NewText("Учётные данные по умолчанию: admin/admin", color.White)
	infoLabel.TextSize = 12

	bgRect := canvas.NewRectangle(parseColor(PrimaryColor))
	bgRect.SetMinSize(fyne.NewSize(1024, 768))

	return container.NewStack(
		bgRect,
		container.NewCenter(container.NewVBox(
			form,
			widget.NewSeparator(),
			container.NewCenter(infoLabel),
		)),
	)
}

func (f *FyneApp) showScreen(screenName string) {
	var screen fyne.CanvasObject

	switch screenName {
	case "home":
		screen = f.createHomeScreen()
	case "dataset":
		screen = f.createDatasetScreen()
	case "stats":
		if !f.requireRole("admin", "analyst") {
			return
		}
		screen = f.createStatsScreen()
	case "report":
		if !f.requireRole("admin") {
			return
		}
		screen = f.createReportScreen()
	case "map":
		screen = f.createMapScreen()
	case "settings":
		if !f.requireRole("admin") {
			return
		}
		screen = f.createSettingsScreen()
	case "camera":
		screen = f.createCameraScreen()
	default:
		return
	}

	f.screenMap[screenName] = screen
	f.currentScreen = screenName
	f.mainWin.SetContent(screen)
}

func (f *FyneApp) createHomeScreen() fyne.CanvasObject {

	titleBar := f.createTitleBar()

	classifications, err := Database.GetClassifications(nil, nil, nil, nil, nil)
	if err != nil {
		log.Printf("Ошибка получения классификаций: %v", err)
		classifications = []db.Classification{}
	}

	demoData := false
	if len(classifications) == 0 {
		demoData = true
		now := time.Now()
		classifications = []db.Classification{
			{ClassificationID: 1, Gender: "male", Probability: 0.91, Timestamp: now.Add(-10 * time.Minute)},
			{ClassificationID: 2, Gender: "female", Probability: 0.87, Timestamp: now.Add(-5 * time.Minute)},
			{ClassificationID: 3, Gender: "male", Probability: 0.94, Timestamp: now.Add(-2 * time.Minute)},
		}
	}

	maleCount := 0
	femaleCount := 0
	for _, c := range classifications {
		if c.Gender == "male" {
			maleCount++
		} else {
			femaleCount++
		}
	}

	summaryLabel := canvas.NewText(
		fmt.Sprintf("Всего анализов: %d | Самцов: %d | Самок: %d",
			len(classifications), maleCount, femaleCount),
		color.Black,
	)
	summaryLabel.TextSize = 16
	summaryLabel.TextStyle.Bold = true

	maxRows := 12
	if len(classifications) < maxRows {
		maxRows = len(classifications)
	}

	resultsTable := widget.NewTable(
		func() (int, int) {
			if maxRows == 0 {
				return 1, 4
			}
			return maxRows + 1, 4
		},
		func() fyne.CanvasObject {
			label := widget.NewLabel("cell")
			label.TextStyle.Bold = false
			return label
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)

			if i.Row == 0 {
				label.TextStyle.Bold = true
				switch i.Col {
				case 0:
					label.SetText("ID")
				case 1:
					label.SetText("Пол")
				case 2:
					label.SetText("Вероятность")
				case 3:
					label.SetText("Время")
				}
				return
			}

			if i.Row-1 < len(classifications) {
				c := classifications[i.Row-1]
				label.TextStyle.Bold = false
				switch i.Col {
				case 0:
					label.SetText(fmt.Sprintf("%d", c.ClassificationID))
				case 1:
					label.SetText(c.Gender)
				case 2:
					label.SetText(fmt.Sprintf("%.1f%%", c.Probability*100))
				case 3:
					label.SetText(c.Timestamp.Format("2006-01-02 15:04"))
				}
			}
		},
	)
	resultsTable.SetColumnWidth(0, 50)
	resultsTable.SetColumnWidth(1, 100)
	resultsTable.SetColumnWidth(2, 120)
	resultsTable.SetColumnWidth(3, 150)

	scroll := container.NewVScroll(resultsTable)
	scroll.SetMinSize(fyne.NewSize(700, 360))

	summarySubtitle := ""
	if demoData {
		summarySubtitle = "Показаны демо-данные"
	}

	refreshBtn := widget.NewButton("Обновить", func() {
		f.showScreen("home")
	})
	summaryCard := widget.NewCard("Итоги", summarySubtitle, container.NewVBox(
		summaryLabel,
		refreshBtn,
	))

	tableCard := widget.NewCard("Последние распознавания", summarySubtitle, scroll)

	datasetBtn := widget.NewButton("Выбор набора данных", func() {
		f.showScreen("dataset")
	})
	datasetBtn.Importance = widget.MediumImportance

	statsBtn := widget.NewButton("Отображение работы нейронной сети", func() {
		f.showScreen("stats")
	})
	statsBtn.Importance = widget.MediumImportance

	cameraBtn := widget.NewButton("Просмотр вида с камеры", func() {
		f.showScreen("camera")
	})
	cameraBtn.Importance = widget.MediumImportance

	mapBtn := widget.NewButton("Графический вид движения телеги", func() {
		f.showScreen("map")
	})
	mapBtn.Importance = widget.MediumImportance

	reportBtn := widget.NewButton("Просмотр отчета", func() {
		f.showScreen("report")
	})
	reportBtn.Importance = widget.MediumImportance

	websiteBtn := widget.NewButton("Переход на сайт", func() {
		dialog.ShowInformation("Информация", "Открытие сайта...", f.mainWin)
	})
	websiteBtn.Importance = widget.LowImportance

	startBtn := widget.NewButton("Запуск системы", func() {
		if f.demoRunning {
			dialog.ShowInformation("Система", "Демо уже запущено", f.mainWin)
			return
		}
		if CurrentUser == nil || f.currentSessionID == 0 {
			dialog.ShowError(fmt.Errorf("войдите в систему прежде чем запускать"), f.mainWin)
			return
		}
		f.startDemoClassification()
		dialog.ShowInformation("Система", "Запущена демонстрация обработки изображений", f.mainWin)
	})
	startBtn.Importance = widget.HighImportance

	stopBtn := widget.NewButton("Остановка", func() {
		if !f.demoRunning {
			dialog.ShowInformation("Система", "Демо не запущено", f.mainWin)
			return
		}
		f.stopDemoClassification()
		dialog.ShowInformation("Система", "Демонстрация остановлена", f.mainWin)
	})
	stopBtn.Importance = widget.HighImportance

	localDemoBtn := widget.NewButton("Подписка ИИ", func() {
		if f.localRunning {
			f.stopLocalDemo()
			dialog.ShowInformation("Система", "Подписка ИИ (демо) остановлена", f.mainWin)
			return
		}
		if CurrentUser == nil || f.currentSessionID == 0 {
			dialog.ShowError(fmt.Errorf("войдите в систему прежде чем запускать демо"), f.mainWin)
			return
		}
		f.startLocalDemo(8 * time.Second)
		dialog.ShowInformation("Система", "Подписка ИИ (демо) запущена", f.mainWin)
	})
	localDemoBtn.Importance = widget.MediumImportance

	buttonGrid := container.NewGridWithColumns(2,
		datasetBtn,
		statsBtn,
		cameraBtn,
		mapBtn,
		reportBtn,
		websiteBtn,
	)

	rightControls := container.NewVBox(
		startBtn,
		stopBtn,
		localDemoBtn,
		layout.NewSpacer(),
	)

	tableWithControls := container.NewBorder(
		nil, nil, nil, rightControls,
		tableCard,
	)

	statsContent := container.NewVBox(
		summaryCard,
		widget.NewSeparator(),
		tableWithControls,
	)

	content := container.NewBorder(
		titleBar,
		buttonGrid,
		nil,
		nil,
		statsContent,
	)

	return container.NewStack(
		canvas.NewRectangle(parseColor(BGColor)),
		content,
	)
}

// createDatasetScreen создаёт экран выбора датасета
func (f *FyneApp) createDatasetScreen() fyne.CanvasObject {
	titleBar := f.createTitleBarWithBack("home")

	title := canvas.NewText("Выберите набор данных", color.White)
	title.TextSize = 20
	title.TextStyle.Bold = true

	chickenBtn := widget.NewButton("DATASET цыплята", func() {
		log.Println("Загрузка датасета цыплят...")
		dialog.ShowInformation("Информация", "Датасет цыплят загружен", f.mainWin)
		f.showScreen("home")
	})
	chickenBtn.Importance = widget.HighImportance

	duckBtn := widget.NewButton("DATASET утята", func() {
		log.Println("Загрузка датасета утят...")
		dialog.ShowInformation("Информация", "Датасет утят загружен", f.mainWin)
		f.showScreen("home")
	})
	duckBtn.Importance = widget.HighImportance

	turkeyBtn := widget.NewButton("DATASET индюшки", func() {
		log.Println("Загрузка датасета индюшек...")
		dialog.ShowInformation("Информация", "Датасет индюшек загружен", f.mainWin)
		f.showScreen("home")
	})
	turkeyBtn.Importance = widget.HighImportance

	content := container.NewVBox(
		container.NewCenter(title),
		widget.NewSeparator(),
		container.NewCenter(container.NewVBox(
			chickenBtn,
			duckBtn,
			turkeyBtn,
		)),
	)

	return container.NewBorder(
		titleBar, nil, nil, nil,
		content,
	)
}

// createStatsScreen создаёт экран статистики
func (f *FyneApp) createStatsScreen() fyne.CanvasObject {
	refreshBtn := widget.NewButton("Обновить", func() {
		f.showScreen("stats")
	})
	titleBar := f.createTitleBarWithBack("home")

	title := canvas.NewText("Отображение работы нейронной сети", color.Black)
	title.TextSize = 20
	title.TextStyle.Bold = true

	classifications, err := Database.GetClassifications(nil, nil, nil, nil, nil)
	if err != nil {
		log.Printf("Ошибка получения классификаций: %v", err)
		classifications = []db.Classification{}
	}

	maxRows := 10
	if len(classifications) < maxRows {
		maxRows = len(classifications)
	}

	resultsTable := widget.NewTable(
		func() (int, int) {
			if maxRows == 0 {
				return 1, 4
			}
			return maxRows + 1, 4
		},
		func() fyne.CanvasObject {
			label := widget.NewLabel("cell")
			label.TextStyle.Bold = false
			return label
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)

			if i.Row == 0 {
				label.TextStyle.Bold = true
				switch i.Col {
				case 0:
					label.SetText("ID")
				case 1:
					label.SetText("Пол")
				case 2:
					label.SetText("Вероятность")
				case 3:
					label.SetText("Время")
				}
				return
			}

			if i.Row-1 < len(classifications) {
				c := classifications[i.Row-1]
				label.TextStyle.Bold = false
				switch i.Col {
				case 0:
					label.SetText(fmt.Sprintf("%d", c.ClassificationID))
				case 1:
					label.SetText(c.Gender)
				case 2:
					label.SetText(fmt.Sprintf("%.1f%%", c.Probability*100))
				case 3:
					label.SetText(c.Timestamp.Format("2006-01-02 15:04"))
				}
			}
		},
	)
	resultsTable.SetColumnWidth(0, 50)
	resultsTable.SetColumnWidth(1, 100)
	resultsTable.SetColumnWidth(2, 120)
	resultsTable.SetColumnWidth(3, 150)

	resultsScroll := container.NewVScroll(resultsTable)
	resultsScroll.SetMinSize(fyne.NewSize(700, 360))

	maleCount := 0
	femaleCount := 0
	for _, c := range classifications {
		if c.Gender == "male" {
			maleCount++
		} else {
			femaleCount++
		}
	}

	statsLabel := canvas.NewText(
		fmt.Sprintf("Всего анализов: %d | Самцов: %d | Самок: %d",
			len(classifications), maleCount, femaleCount),
		color.Black,
	)
	statsLabel.TextSize = 14
	statsLabel.TextStyle.Bold = true

	mapBtn := widget.NewButton("Просмотр маршрута", func() {
		f.showScreen("map")
	})

	content := container.NewVBox(
		container.NewCenter(title),
		widget.NewSeparator(),
		container.NewCenter(statsLabel),
		container.NewCenter(refreshBtn),
		widget.NewSeparator(),
		widget.NewLabel("Последние результаты:"),
		resultsScroll,
		widget.NewSeparator(),
		container.NewCenter(mapBtn),
	)

	return container.NewBorder(
		titleBar, nil, nil, nil,
		content,
	)
}

// createReportScreen создаёт экран просмотра отчётов
func (f *FyneApp) createReportScreen() fyne.CanvasObject {
	titleBar := f.createTitleBarWithBack("home")

	title := canvas.NewText("Просмотр отчёта", color.White)
	title.TextSize = 20
	title.TextStyle.Bold = true

	genderSelect := widget.NewSelect(
		[]string{"Все", "male", "female"},
		func(s string) {
			log.Printf("Выбран пол: %s", s)
		},
	)
	genderSelect.SetSelected("Все")

	startDateEntry := widget.NewEntry()
	startDateEntry.SetPlaceHolder("Начальная дата (YYYY-MM-DD)")

	endDateEntry := widget.NewEntry()
	endDateEntry.SetPlaceHolder("Конечная дата (YYYY-MM-DD)")

	minProbEntry := widget.NewEntry()
	minProbEntry.SetPlaceHolder("Мин. вероятность (0.0-1.0)")

	maxProbEntry := widget.NewEntry()
	maxProbEntry.SetPlaceHolder("Макс. вероятность (0.0-1.0)")

	classifications, err := Database.GetClassifications(nil, nil, nil, nil, nil)
	if err != nil {
		log.Printf("Ошибка получения классификаций для отчёта: %v", err)
		classifications = []db.Classification{}
	}

	resultsLabel := widget.NewLabel("Все результаты:")

	var reportTable *widget.Table
	var maxRows int

	applyBtn := widget.NewButton("Применить фильтры", func() {

		var genderPtr *string
		if genderSelect.Selected != "Все" && genderSelect.Selected != "" {
			g := genderSelect.Selected
			genderPtr = &g
		}

		var startPtr *time.Time
		var endPtr *time.Time
		if s := startDateEntry.Text; s != "" {
			t, err := time.Parse("2006-01-02", s)
			if err != nil {
				dialog.ShowError(fmt.Errorf("некорректная начальная дата: %w", err), f.mainWin)
				return
			}
			startPtr = &t
		}
		if s := endDateEntry.Text; s != "" {
			t, err := time.Parse("2006-01-02", s)
			if err != nil {
				dialog.ShowError(fmt.Errorf("некорректная конечная дата: %w", err), f.mainWin)
				return
			}

			tEnd := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endPtr = &tEnd
		}

		var minPtr *float64
		var maxPtr *float64
		if s := minProbEntry.Text; s != "" {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil {
				dialog.ShowError(fmt.Errorf("некорректная мин. вероятность: %w", err), f.mainWin)
				return
			}
			if v < 0 {
				v = 0
			}
			if v > 1 {
				v = 1
			}
			minPtr = &v
		}
		if s := maxProbEntry.Text; s != "" {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil {
				dialog.ShowError(fmt.Errorf("некорректная макс. вероятность: %w", err), f.mainWin)
				return
			}
			if v < 0 {
				v = 0
			}
			if v > 1 {
				v = 1
			}
			maxPtr = &v
		}

		filtered, err := Database.GetClassifications(genderPtr, startPtr, endPtr, minPtr, maxPtr)
		if err != nil {
			dialog.ShowError(fmt.Errorf("ошибка получения классификаций: %w", err), f.mainWin)
			return
		}
		classifications = filtered

		maxRows = 20
		if len(classifications) < maxRows {
			maxRows = len(classifications)
		}

		resultsLabel.SetText(fmt.Sprintf("Результаты: %d записей", len(classifications)))

		reportTable.Refresh()
		log.Printf("Применены фильтры: пол=%v, дата=%v-%v, вероятность=%v-%v (записей: %d)",
			genderPtr,
			startPtr,
			endPtr,
			minPtr,
			maxPtr,
			len(classifications),
		)
	})

	maxRows = 20
	if len(classifications) < maxRows {
		maxRows = len(classifications)
	}

	reportTable = widget.NewTable(
		func() (int, int) {
			if maxRows == 0 {
				return 1, 4
			}
			return maxRows + 1, 4
		},
		func() fyne.CanvasObject {
			label := widget.NewLabel("cell")
			label.TextStyle.Bold = false
			return label
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)

			if i.Row == 0 {
				label.TextStyle.Bold = true
				switch i.Col {
				case 0:
					label.SetText("ID")
				case 1:
					label.SetText("Пол")
				case 2:
					label.SetText("Вероятность")
				case 3:
					label.SetText("Время")
				}
				return
			}

			if i.Row-1 < len(classifications) {
				c := classifications[i.Row-1]
				label.TextStyle.Bold = false
				switch i.Col {
				case 0:
					label.SetText(fmt.Sprintf("%d", c.ClassificationID))
				case 1:
					label.SetText(c.Gender)
				case 2:
					label.SetText(fmt.Sprintf("%.1f%%", c.Probability*100))
				case 3:
					label.SetText(c.Timestamp.Format("2006-01-02 15:04"))
				}
			}
		},
	)

	reportTable.SetColumnWidth(0, 50)
	reportTable.SetColumnWidth(1, 100)
	reportTable.SetColumnWidth(2, 120)
	reportTable.SetColumnWidth(3, 150)

	reportScroll := container.NewVScroll(reportTable)
	reportScroll.SetMinSize(fyne.NewSize(700, 250))

	pdfBtn := widget.NewButton("Отчет (PDF)", func() {
		pdfPath := filepath.Join(os.Getenv("HOME"), "Desktop", fmt.Sprintf("report_%d.pdf", time.Now().Unix()))

		var reports []export.Report
		for _, c := range classifications {
			reports = append(reports, export.Report{
				ID:         fmt.Sprintf("%d", c.ClassificationID),
				Gender:     c.Gender,
				Confidence: c.Probability,
				Time:       c.Timestamp,
			})
		}

		file, err := os.Create(pdfPath)
		if err != nil {
			dialog.ShowError(fmt.Errorf("ошибка создания PDF: %w", err), f.mainWin)
			return
		}
		defer file.Close()

		if err := export.ExportPDF(file, reports); err != nil {
			dialog.ShowError(fmt.Errorf("ошибка генерации PDF: %w", err), f.mainWin)
			return
		}

		dialog.ShowInformation("Успех", fmt.Sprintf("PDF сохранён: %s", pdfPath), f.mainWin)
		if CurrentUser != nil {
			_ = Database.LogAudit(&CurrentUser.UserID, "export_pdf", pdfPath)
		}
	})

	printBtn := widget.NewButton("Печать", func() {
		dialog.ShowInformation("Информация", "Отправка на печать...", f.mainWin)
		if CurrentUser != nil {
			_ = Database.LogAudit(&CurrentUser.UserID, "print", "report screen")
		}
	})

	csvBtn := widget.NewButton("Экспорт (CSV)", func() {
		csvPath := filepath.Join(os.Getenv("HOME"), "Desktop", fmt.Sprintf("report_%d.csv", time.Now().Unix()))

		var reports []export.Report
		for _, c := range classifications {
			reports = append(reports, export.Report{
				ID:         fmt.Sprintf("%d", c.ClassificationID),
				Gender:     c.Gender,
				Confidence: c.Probability,
				Time:       c.Timestamp,
			})
		}

		file, err := os.Create(csvPath)
		if err != nil {
			dialog.ShowError(fmt.Errorf("ошибка создания CSV: %w", err), f.mainWin)
			return
		}
		defer file.Close()

		if err := export.ExportCSV(file, reports); err != nil {
			dialog.ShowError(fmt.Errorf("ошибка генерации CSV: %w", err), f.mainWin)
			return
		}

		dialog.ShowInformation("Успех", fmt.Sprintf("CSV сохранён: %s", csvPath), f.mainWin)
		if CurrentUser != nil {
			_ = Database.LogAudit(&CurrentUser.UserID, "export_csv", csvPath)
		}
	})

	content := container.NewVBox(
		container.NewCenter(title),
		widget.NewSeparator(),
		widget.NewCard("Фильтры", "", container.NewVBox(
			genderSelect,
			startDateEntry,
			endDateEntry,
			minProbEntry,
			maxProbEntry,
			applyBtn,
		)),
		widget.NewSeparator(),
		resultsLabel,
		reportScroll,
		widget.NewSeparator(),
		container.NewHBox(
			pdfBtn,
			printBtn,
			csvBtn,
		),
	)

	return container.NewBorder(
		titleBar, nil, nil, nil,
		content,
	)
}

// createMapScreen создаёт экран карты маршрута
func (f *FyneApp) createMapScreen() fyne.CanvasObject {
	titleBar := f.createTitleBarWithBack("home")

	title := canvas.NewText("Графический вид движения телеги по маршруту", color.White)
	title.TextSize = 20
	title.TextStyle.Bold = true

	mapRect := canvas.NewRectangle(color.White)
	mapRect.SetMinSize(fyne.NewSize(800, 500))

	mapLabel := canvas.NewText("Карта маршрута", color.White)
	mapLabel.TextSize = 16

	content := container.NewVBox(
		container.NewCenter(title),
		widget.NewSeparator(),
		container.NewCenter(container.NewStack(
			mapRect,
			container.NewCenter(mapLabel),
		)),
	)

	return container.NewBorder(
		titleBar, nil, nil, nil,
		content,
	)
}

// createSettingsScreen создаёт экран настроек
func (f *FyneApp) createSettingsScreen() fyne.CanvasObject {
	titleBar := f.createTitleBarWithBack("home")

	title := canvas.NewText("Настройки", color.White)
	title.TextSize = 20
	title.TextStyle.Bold = true

	ipEntry := widget.NewEntry()
	ipEntry.SetText(AppConfig.GetSocketIP())
	ipEntry.SetPlaceHolder("IP адрес")

	portEntry := widget.NewEntry()
	portEntry.SetText(fmt.Sprintf("%d", AppConfig.SocketPort))
	portEntry.SetPlaceHolder("Порт")

	// БД
	dbPathEntry := widget.NewEntry()
	dbPathEntry.SetText(AppConfig.DBPath)
	dbPathEntry.SetPlaceHolder("Путь к БД")

	// Резервное копирование
	backupCheck := widget.NewCheck("Включить резервное копирование", func(b bool) {
		AppConfig.SetBackupEnabled(b)
	})
	backupCheck.Checked = AppConfig.BackupEnabled

	// Смена пароля
	oldPassEntry := widget.NewPasswordEntry()
	oldPassEntry.SetPlaceHolder("Старый пароль")

	newPassEntry := widget.NewPasswordEntry()
	newPassEntry.SetPlaceHolder("Новый пароль")

	changePassBtn := widget.NewButton("Изменить пароль", func() {
		if oldPassEntry.Text == "" || newPassEntry.Text == "" {
			dialog.ShowError(fmt.Errorf("заполните оба поля"), f.mainWin)
			return
		}

		err := Database.ChangePassword(CurrentUser.UserID, oldPassEntry.Text, newPassEntry.Text)
		if err != nil {
			dialog.ShowError(err, f.mainWin)
			return
		}

		dialog.ShowInformation("Успех", "Пароль изменён", f.mainWin)
		_ = Database.LogAudit(&CurrentUser.UserID, "change_password", "user requested password change")
		oldPassEntry.SetText("")
		newPassEntry.SetText("")
	})

	// Сохранение настроек
	saveBtn := widget.NewButton("Сохранить настройки", func() {
		AppConfig.SetSocketIP(ipEntry.Text)
		port := 0
		_, err := fmt.Sscanf(portEntry.Text, "%d", &port)
		if err != nil {
			dialog.ShowError(fmt.Errorf("неверный порт"), f.mainWin)
			return
		}
		AppConfig.SocketPort = port
		AppConfig.DBPath = dbPathEntry.Text

		if err := AppConfig.Save(); err != nil {
			dialog.ShowError(err, f.mainWin)
			return
		}

		dialog.ShowInformation("Успех", "Настройки сохранены", f.mainWin)
	})

	content := container.NewVBox(
		container.NewCenter(title),
		widget.NewSeparator(),
		widget.NewCard("Сокет", "", container.NewVBox(
			widget.NewLabel("IP адрес:"),
			ipEntry,
			widget.NewLabel("Порт:"),
			portEntry,
		)),
		widget.NewCard("База данных", "", container.NewVBox(
			widget.NewLabel("Путь:"),
			dbPathEntry,
			backupCheck,
		)),
		widget.NewCard("Смена пароля", "", container.NewVBox(
			oldPassEntry,
			newPassEntry,
			changePassBtn,
		)),
		widget.NewSeparator(),
		container.NewCenter(saveBtn),
	)

	return container.NewBorder(
		titleBar, nil, nil, nil,
		content,
	)
}

// createTitleBar создаёт верхнюю панель с кнопкой выхода
func (f *FyneApp) createTitleBar() fyne.CanvasObject {
	helpBtn := widget.NewButton("Справка", func() {
		f.showHelpDialog()
	})
	helpBtn.Importance = widget.LowImportance

	aboutBtn := widget.NewButton("О программе", func() {
		f.showAboutDialog()
	})
	aboutBtn.Importance = widget.LowImportance

	settingsBtn := widget.NewButton("Настройки", func() {
		f.showScreen("settings")
	})
	settingsBtn.Importance = widget.LowImportance

	logoutBtn := widget.NewButton("Выход", func() {
		if f.currentSessionID > 0 {
			Database.EndSession(f.currentSessionID)
		}
		if CurrentUser != nil {
			_ = Database.LogAudit(&CurrentUser.UserID, "logout", "user initiated logout")
		}
		f.showScreen("home")
		f.mainWin.SetContent(f.createAuthScreen())
	})
	logoutBtn.Importance = widget.HighImportance

	return container.NewHBox(
		helpBtn,
		aboutBtn,
		settingsBtn,
		layout.NewSpacer(),
		logoutBtn,
	)
}

// createTitleBarWithBack создаёт верхнюю панель с кнопкой возврата
func (f *FyneApp) createTitleBarWithBack(backScreen string) fyne.CanvasObject {
	backBtn := widget.NewButton("← Вернуться", func() {
		f.showScreen(backScreen)
	})
	backBtn.Importance = widget.MediumImportance

	return container.NewHBox(
		backBtn,
		layout.NewSpacer(),
	)
}

// createCameraScreen создаёт экран просмотра видео
func (f *FyneApp) createCameraScreen() fyne.CanvasObject {
	titleBar := f.createTitleBarWithBack("home")

	videoWidget := f.createVideoWidget()

	f.startCameraFileFeed()

	return container.NewBorder(
		titleBar, nil, nil, nil,
		container.NewCenter(videoWidget),
	)
}

// createVideoWidget создаёт виджет видео
func (f *FyneApp) createVideoWidget() *fyne.Container {
	videoRect := canvas.NewRectangle(color.NRGBA{R: 50, G: 50, B: 50, A: 255})
	videoRect.SetMinSize(fyne.NewSize(640, 480))

	videoLabel := canvas.NewText("📷 Видео с камеры (демо)", color.White)
	videoLabel.TextSize = 18

	f.videoContainer = container.NewStack(
		videoRect,
		container.NewCenter(videoLabel),
	)

	return f.videoContainer
}

// showFullscreenCamera показывает видео на весь экран
func (f *FyneApp) showFullscreenCamera() {
	fullscreenWin := f.app.NewWindow("Просмотр видео")
	fullscreenWin.Resize(fyne.NewSize(1024, 768))

	videoWidget := f.createVideoWidget()

	closeBtn := widget.NewButton("Закрыть", func() {
		fullscreenWin.Close()
	})

	content := container.NewBorder(
		nil, closeBtn, nil, nil,
		videoWidget,
	)

	fullscreenWin.SetContent(content)
	fullscreenWin.Show()
}

// showHelpDialog показывает краткую справку по приложению
func (f *FyneApp) showHelpDialog() {
	helpText := ""
	helpText += "1) Вход: admin/admin (по умолчанию)\n"
	helpText += "2) Главная: онлайн‑видео с камеры, отображение пола и вероятности в реальном времени\n"
	helpText += "3) Анализ: модуль ИИ принимает поток с камеры, определяет male/female и пишет результат в БД\n"
	helpText += "4) Отчеты/Статистика: все сессии и классификации доступны в разделе ‘Отображение работы нейронной сети’\n"
	helpText += "5) Данные: результаты можно фильтровать по полу, дате, вероятности; поддерживается экспорт/просмотр отчета\n"
	helpText += "6) Подключение ИИ: параметры IP/порт задаются в конфигурации, подключение выполняется автоматически при старте\n"
	dialog.ShowInformation("Справка", helpText, f.mainWin)
}

// showAboutDialog показывает сведения о программе
func (f *FyneApp) showAboutDialog() {
	aboutText := fmt.Sprintf(
		"Определение пола цыплят на базе ИИ\nВерсия: %s\nНазначение: онлайн-детекция пола из видеопотока камеры с расчётом вероятности и ведением статистики\nКомпоненты: UI (Fyne), модуль ИИ (Python/Jetson), БД SQLite для сессий и классификаций\nТребования: подключенная камера, доступ к ИИ модулю по сети, корректно заполненная конфигурация",
		Version,
	)
	dialog.ShowInformation("О программе", aboutText, f.mainWin)
}

func parseColor(hex string) color.Color {
	var r, g, b uint8
	fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

// startDemoClassification запускает цикл обработки изображений из каталога photos_to_analyze
func (f *FyneApp) startDemoClassification() {
	f.demoStop = make(chan struct{})
	f.demoRunning = true

	f.ai = NewAIConnector(AppConfig.SocketHost, AppConfig.SocketPort)
	if err := f.ai.Connect(); err != nil {
		dialog.ShowError(fmt.Errorf("не удалось подключиться к ИИ: %w", err), f.mainWin)
		f.demoRunning = false
		close(f.demoStop)
		return
	}

	imgDir := filepath.Join("photos_to_analyze")
	entries, err := os.ReadDir(imgDir)
	if err != nil {
		dialog.ShowError(fmt.Errorf("не удалось прочитать каталог изображений: %w", err), f.mainWin)
		f.demoRunning = false
		_ = f.ai.Disconnect()
		close(f.demoStop)
		return
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := filepath.Ext(name)
		switch ext {
		case ".jpg", ".jpeg", ".png":
			files = append(files, filepath.Join(imgDir, name))
		}
	}
	if len(files) == 0 {
		dialog.ShowInformation("Демо", "В каталоге photos_to_analyze нет изображений", f.mainWin)
	}

	go func() {
		defer func() {
			_ = f.ai.Disconnect()
			f.demoRunning = false
		}()
		idx := 0
		for {
			select {
			case <-f.demoStop:
				return
			default:
			}
			if len(files) == 0 {
				time.Sleep(1 * time.Second)
				continue
			}
			path := files[idx%len(files)]
			gender, prob, err := f.ai.SendImage(path)
			if err != nil {
				log.Printf("ошибка ИИ ответа для %s: %v", path, err)
			} else {
				if err := Database.InsertClassification(f.currentSessionID, gender, prob); err != nil {
					log.Printf("ошибка записи классификации: %v", err)
				}
			}
			idx++
			time.Sleep(700 * time.Millisecond)
		}
	}()
	f.startAutoRefresh()
}

// stopDemoClassification останавливает цикл обработки
func (f *FyneApp) stopDemoClassification() {
	if f.demoStop != nil {
		close(f.demoStop)
	}
	f.stopAutoRefreshIfIdle()
}

func (f *FyneApp) startPushSubscription() {
	f.pushStop = make(chan struct{})
	f.pushRunning = true

	if f.ai == nil {
		f.ai = NewAIConnector(AppConfig.SocketHost, AppConfig.SocketPort)
	}

	// Подписка на push: сохраняем каждое сообщение в БД
	_ = f.ai.ListenPush(func(gender string, prob float64) {
		_ = Database.InsertClassification(f.currentSessionID, gender, prob)
	}, f.pushStop)
	f.startAutoRefresh()
}

func (f *FyneApp) stopPushSubscription() {
	if f.pushStop != nil {
		close(f.pushStop)
		f.pushStop = nil
	}
	if f.ai != nil {
		f.ai.StopListener()
	}
	f.pushRunning = false
	f.stopAutoRefreshIfIdle()
}

// startLocalDemo периодически вставляет случайные классификации в БД без сервера
func (f *FyneApp) startLocalDemo(interval time.Duration) {
	if interval <= 0 {
		interval = 8 * time.Second
	}
	f.localStop = make(chan struct{})
	f.localRunning = true
	f.startAutoRefresh()
	rand.Seed(time.Now().UnixNano())
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-f.localStop:
				f.localRunning = false
				f.stopAutoRefreshIfIdle()
				return
			case <-ticker.C:
				gender := "female"
				if rand.Intn(2) == 0 {
					gender = "male"
				}
				prob := 0.5 + rand.Float64()*0.5
				if err := Database.InsertClassification(f.currentSessionID, gender, prob); err != nil {
					log.Printf("локальный демо: ошибка записи: %v", err)
				}
			}
		}
	}()
}

func (f *FyneApp) stopLocalDemo() {
	if f.localStop != nil {
		close(f.localStop)
		f.localStop = nil
	}
}

// startAutoRefresh периодически перерисовывает текущий экран (home/stats) для отображения новых данных
func (f *FyneApp) startAutoRefresh() {
	if f.refreshTicker != nil {
		return
	}
	f.refreshTicker = time.NewTicker(2 * time.Second)
	go func() {
		for range f.refreshTicker.C {
			if f.currentScreen == "home" || f.currentScreen == "stats" {
				fyne.Do(func() { f.showScreen(f.currentScreen) })
			}
		}
	}()
}

// stopAutoRefreshIfIdle останавливает автообновление, если ни демо, ни подписка не активны
func (f *FyneApp) stopAutoRefreshIfIdle() {
	if f.demoRunning || f.pushRunning || f.localRunning {
		return
	}
	if f.refreshTicker != nil {
		f.refreshTicker.Stop()
		f.refreshTicker = nil
	}
}

// startCameraFileFeed периодически читает файл кадра и обновляет виджет
func (f *FyneApp) startCameraFileFeed() {
	framePath := filepath.Join("tmp", "webcam.jpg")
	_ = os.MkdirAll("tmp", 0o755)

	f.videoPlaying = true
	if f.videoTicker != nil {
		f.videoTicker.Stop()
	}
	f.videoTicker = time.NewTicker(200 * time.Millisecond)
	go func() {
		for range f.videoTicker.C {
			if !f.videoPlaying {
				return
			}
			if _, err := os.Stat(framePath); err == nil {
				img := canvas.NewImageFromFile(framePath)
				img.FillMode = canvas.ImageFillOriginal
				fyne.Do(func() {
					f.videoContainer.Objects = []fyne.CanvasObject{
						f.videoContainer.Objects[0],
						container.NewCenter(img),
					}
					f.videoContainer.Refresh()
				})
			}
		}
	}()
}
