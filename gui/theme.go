package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// ModernTheme is a modern, professional theme with better color contrast
type ModernTheme struct {
	fyne.Theme
}

func NewModernTheme() *ModernTheme {
	return &ModernTheme{Theme: theme.DefaultTheme()}
}

func (t *ModernTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	// Modern color palette
	switch name {
	// Background colors
	case theme.ColorNameBackground:
		return color.RGBA{R: 18, G: 18, B: 24, A: 255} // Dark blue-gray background
	case theme.ColorNameInputBackground:
		return color.RGBA{R: 30, G: 30, B: 40, A: 255} // Slightly lighter for inputs
	case theme.ColorNameMenuBackground:
		return color.RGBA{R: 40, G: 40, B: 50, A: 255}
	case theme.ColorNameOverlayBackground:
		return color.RGBA{R: 20, G: 20, B: 30, A: 230}

	// Text colors
	case theme.ColorNameForeground:
		return color.RGBA{R: 240, G: 240, B: 245, A: 255} // Light gray text
	case theme.ColorNameDisabled:
		return color.RGBA{R: 120, G: 120, B: 130, A: 255} // Medium gray for disabled
	case theme.ColorNamePlaceHolder:
		return color.RGBA{R: 150, G: 150, B: 160, A: 255}
	case theme.ColorNameError:
		return color.RGBA{R: 255, G: 87, B: 87, A: 255} // Soft red for errors

	// Button colors
	case theme.ColorNamePrimary:
		return color.RGBA{R: 59, G: 130, B: 246, A: 255} // Modern blue
	case theme.ColorNameHover:
		return color.RGBA{R: 37, G: 99, B: 235, A: 255} // Darker blue on hover
	case theme.ColorNamePressed:
		return color.RGBA{R: 29, G: 78, B: 216, A: 255} // Even darker when pressed

	// Success/Status colors
	case theme.ColorNameSuccess:
		return color.RGBA{R: 34, G: 197, B: 94, A: 255} // Green for success
	case theme.ColorNameWarning:
		return color.RGBA{R: 245, G: 158, B: 11, A: 255} // Amber for warnings

	// Border colors
	// Note: Fyne doesn't have ColorNameBorder constant, using foreground for borders
	case theme.ColorNameSeparator:
		return color.RGBA{R: 50, G: 50, B: 60, A: 255}

	// Scroll bar
	case theme.ColorNameScrollBar:
		return color.RGBA{R: 80, G: 80, B: 90, A: 255}

	default:
		return t.Theme.Color(name, variant)
	}
}

func (t *ModernTheme) Font(style fyne.TextStyle) fyne.Resource {
	// Use default font for now
	return t.Theme.Font(style)
}

func (t *ModernTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.Theme.Icon(name)
}

func (t *ModernTheme) Size(name fyne.ThemeSizeName) float32 {
	return t.Theme.Size(name)
}

// Status colors for indicators
var (
	StatusRunning  = color.RGBA{R: 34, G: 197, B: 94, A: 255}   // Green
	StatusStopped  = color.RGBA{R: 120, G: 120, B: 130, A: 255} // Gray
	StatusStarting = color.RGBA{R: 245, G: 158, B: 11, A: 255}  // Amber
	StatusError    = color.RGBA{R: 239, G: 68, B: 68, A: 255}   // Red
	StatusNgrok    = color.RGBA{R: 139, G: 92, B: 246, A: 255}  // Purple for ngrok
)

// Card background colors
var (
	CardBackground = color.RGBA{R: 30, G: 30, B: 40, A: 255}
	CardBorder     = color.RGBA{R: 50, G: 50, B: 60, A: 255}
)

// Log display colors
var (
	LogBackground = color.RGBA{R: 20, G: 20, B: 25, A: 255}
	LogText       = color.RGBA{R: 220, G: 220, B: 230, A: 255}
	LogTimestamp  = color.RGBA{R: 150, G: 150, B: 180, A: 255}
	LogError      = color.RGBA{R: 255, G: 100, B: 100, A: 255}
	LogSuccess    = color.RGBA{R: 100, G: 255, B: 100, A: 255}
	LogInfo       = color.RGBA{R: 100, G: 200, B: 255, A: 255}
)

// Button colors
var (
	ButtonPrimary   = color.RGBA{R: 59, G: 130, B: 246, A: 255}
	ButtonSecondary = color.RGBA{R: 100, G: 100, B: 120, A: 255}
	ButtonSuccess   = color.RGBA{R: 34, G: 197, B: 94, A: 255}
	ButtonDanger    = color.RGBA{R: 239, G: 68, B: 68, A: 255}
)
