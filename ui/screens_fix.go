// Вспомогательная функция для исправления ошибок NewWindow
package main

import "fmt"

// ПРИМЕЧАНИЕ: В Fyne v2.4.4 NewWindow() принимает аргумент (Title)
// Пример правильного использования:
// win := f.app.NewWindow()
// win.SetTitle("Название окна")

// Или проще:
// f.mainWin.SetTitle("Определение пола цыплят на базе ИИ")

// container.NewLabel был заменён на widget.NewLabel

// Для исправления в screens.go замените все вхождения:
// f.app.NewWindow() -> f.app.NewWindow() (работает правильно)
// container.NewLabel() -> widget.NewLabel()

func fixNote() {
	fmt.Println("Исправьте ошибки в screens.go согласно примечаниям выше")
}
