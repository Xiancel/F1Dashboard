package app

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

func RenderTable(title string, columns []table.Column, rows []table.Row) string {
	styles := table.DefaultStyles()

	styles.Header = styles.Header.
		Bold(true).
		Foreground(lipgloss.Color("#FFF")).
		BorderBottom(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#FFF"))

	styles.Selected = lipgloss.NewStyle().
		Foreground(lipgloss.NoColor{}).
		Background(lipgloss.NoColor{}).
		Bold(false)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF0000")).
		Padding(0, 1)

	borderStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#FFF"))

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(false),
		table.WithHeight(len(rows)+1),
	)

	t.SetStyles(styles)

	return titleStyle.Render(title) + "\n" + borderStyle.Render(t.View())
}

func Menu() {
	fmt.Println("======================================")
	fmt.Println("         Formula 1 Dashboard")
	fmt.Println("======================================")

	fmt.Println("1. Driver")
	fmt.Println("2. Constructor")
	fmt.Println("3. Race")
	fmt.Println("4. Exit")
}

func DriverMenu() {
	fmt.Println("======================================")
	fmt.Println("         Driver")
	fmt.Println("======================================")

	fmt.Println("1. Driver Standings")
	fmt.Println("2. Driver Info")
	fmt.Println("3. Driver Career Stats")
	fmt.Println("4. Back")
}

func ConstructorMenu() {
	fmt.Println("======================================")
	fmt.Println("         Constructor")
	fmt.Println("======================================")

	fmt.Println("1. Constructor Standings")
	fmt.Println("2. Back")
}

func ClearScreen() {
	fmt.Print("\033[H\033[2J")
}
