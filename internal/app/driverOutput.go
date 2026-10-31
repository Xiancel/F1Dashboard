package app

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
)

func (a *App) outputDriverStanding(season string) error {
	drivers, err := a.client.GetDriverStandings(season)
	if err != nil {
		return err
	}

	columns := []table.Column{
		{Title: "#", Width: 2},
		{Title: "Name", Width: 25},
		{Title: "Team", Width: 17},
		{Title: "Pts", Width: 3},
	}

	var rows []table.Row
	for _, d := range drivers {
		position := fmt.Sprint(d.Position)
		points := fmt.Sprint(d.Points)
		row := table.Row{
			position, d.Name, d.Team, points,
		}

		rows = append(rows, row)
	}

	fmt.Println(RenderTable("F1 Driver Standings", columns, rows))
	return nil
}

func (a *App) outputDriverInfo(driverID string) error {
	driver, err := a.client.GetDriverInfo(driverID)
	if err != nil {
		return err
	}

	columns := []table.Column{
		{Title: "#", Width: 2},
		{Title: "Name", Width: 25},
		{Title: "Nationality", Width: 11},
		{Title: "Date of Birth", Width: 13},
	}
	number := fmt.Sprint(driver.Number)

	rows := []table.Row{
		{number, driver.Name, driver.Nationality, driver.DateOfBirth.Format("02.01.2006")},
	}
	fmt.Println(RenderTable("Driver Info", columns, rows))
	return nil
}

func (a *App) outputDriverCareerStats(driverID string) error {
	driver, err := a.client.GetDriverCareerStats(driverID)
	if err != nil {
		return err
	}

	colums := []table.Column{
		{Title: "Name", Width: 25},
		{Title: "Win", Width: 3},
		{Title: "2nd", Width: 3},
		{Title: "3rd", Width: 3},
		{Title: "Podiums", Width: 7},
	}

	win := fmt.Sprint(driver.Wins)
	secondPl := fmt.Sprint(driver.SecondPlace)
	thirdPl := fmt.Sprint(driver.ThirdPlace)
	podiums := fmt.Sprint(driver.Podiums)

	rows := []table.Row{
		{driver.Name, win, secondPl, thirdPl, podiums},
	}
	fmt.Println(RenderTable("Driver Career Stats", colums, rows))
	return nil
}
