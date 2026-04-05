package tui

import "github.com/charmbracelet/lipgloss"

var (
	SuccessStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	ErrorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	DimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	BoldStyle    = lipgloss.NewStyle().Bold(true)
	HeaderStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("4")).Bold(true)
)

const MaskedValue = "••••••••"

func Success(msg string) string { return SuccessStyle.Render(msg) }
func Error(msg string) string   { return ErrorStyle.Render(msg) }
func Dim(msg string) string     { return DimStyle.Render(msg) }
func Bold(msg string) string    { return BoldStyle.Render(msg) }
func Header(msg string) string  { return HeaderStyle.Render(msg) }
