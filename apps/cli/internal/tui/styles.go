package tui

import "github.com/charmbracelet/lipgloss"

// PrimaryHex matches the web app's --primary token (lime green).
const PrimaryHex = "#5DE4A0"

var (
	PrimaryStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(PrimaryHex))
	SuccessStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(PrimaryHex))
	ErrorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#F87171"))
	DimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	BoldStyle    = lipgloss.NewStyle().Bold(true)
	HeaderStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color(PrimaryHex)).Bold(true)
)

const MaskedValue = "••••••••"

func Success(msg string) string { return SuccessStyle.Render(msg) }
func Error(msg string) string   { return ErrorStyle.Render(msg) }
func Dim(msg string) string     { return DimStyle.Render(msg) }
func Bold(msg string) string    { return BoldStyle.Render(msg) }
func Header(msg string) string  { return HeaderStyle.Render(msg) }
func Primary(msg string) string { return PrimaryStyle.Render(msg) }
