package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func getAge(creationTime time.Time) string {
	duration := time.Since(creationTime)
	
	days := int(duration.Hours()) / 24
	hours := int(duration.Hours()) % 24
	minutes := int(duration.Minutes()) % 60
	
	if days > 0 {
		return fmt.Sprintf("%dd", days)
	} else if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	} else {
		return fmt.Sprintf("%dm", minutes)
	}
}

var (
	helpBarStyle = lipgloss.NewStyle().
		Background(lipgloss.Color("236")).
		Foreground(lipgloss.Color("252")).
		Padding(0, 1)
	
	emptyStateStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Italic(true).
		MarginTop(2).
		MarginBottom(2)
)

func renderHelpBar(keybindings []string, width int) string {
	content := strings.Join(keybindings, " • ")
	return helpBarStyle.Width(width).Render(content)
}

func renderEmptyState(message, suggestion string) string {
	content := emptyStateStyle.Render(message)
	if suggestion != "" {
		content += "\n" + lipgloss.NewStyle().
			Foreground(lipgloss.Color("180")).
			Render(suggestion)
	}
	return content
}