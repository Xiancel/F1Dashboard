package app

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
)

func (a *App) outputConstructorStandings(season string) error {
	constructors, err := a.client.GetConstructorStandings(season)
	if err != nil {
		return err
	}

	columns := []table.Column{
		{Title: "#", Width: 2},
		{Title: "Name", Width: 17},
		{Title: "Pts", Width: 3},
		{Title: "Wins", Width: 4},
	}

	var rows []table.Row
	for _, c := range constructors {
		position := fmt.Sprint(c.Position)
		points := fmt.Sprint(c.Points)
		wins := fmt.Sprint(c.Wins)

		row := table.Row{
			position, c.Name, points, wins,
		}
		rows = append(rows, row)
	}

	fmt.Println(RenderTable("F1 Constructor Standings", columns, rows))
	return nil
}
