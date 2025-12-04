package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// CustomTheme реализует собственную тему приложения
type CustomTheme struct {
	primaryColor color.Color
	bgColor      color.Color
}

// NewCustomTheme создаёт новую тему
func NewCustomTheme() *CustomTheme {
	return &CustomTheme{
		primaryColor: parseColor(PrimaryColor),
		bgColor:      parseColor(BGColor),
	}
}

// Color возвращает цвет по ID
func (t *CustomTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary:
		return t.primaryColor
	case theme.ColorNameBackground:
		return t.bgColor
	default:
		return theme.DefaultTheme().Color(name, variant)
	}
}

// Icon возвращает иконку по имени
func (t *CustomTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

// Font возвращает шрифт
func (t *CustomTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

// Size возвращает размер элемента
func (t *CustomTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
