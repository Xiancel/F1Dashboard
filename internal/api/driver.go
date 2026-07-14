package api

import (
	"F1Dashboard/internal/api/driver"
	"F1Dashboard/internal/models"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

func (c *Client) GetDriverStandings(season string) ([]models.Driver, error) {
	url := fmt.Sprintf("%s/%s/driverstandings/?format=json", c.BaseURL, season)

	resp, err := c.Client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	var driverResp driver.DriverstandingsResponse
	err = json.NewDecoder(resp.Body).Decode(&driverResp)
	if err != nil {
		return nil, err
	}
	if len(driverResp.MRData.StandingsTable.StandingsLists) == 0 {
		return nil, fmt.Errorf("Driver list empty")
	}
	standings := driverResp.MRData.StandingsTable.StandingsLists[0]

	var drivers []models.Driver
	for _, d := range standings.DriverStandings {
		position, err := strconv.Atoi(d.Position)
		if err != nil {
			return nil, err
		}
		points, err := strconv.ParseFloat(d.Points, 64)
		if err != nil {
			return nil, err
		}
		team := ""
		if len(d.Constructors) > 0 {
			team = d.Constructors[0].Name
		}
		driver := models.Driver{
			Position: position,
			Name:     d.Driver.GivenName + " " + d.Driver.FamilyName,
			Team:     team,
			Points:   points,
		}
		drivers = append(drivers, driver)
	}

	return drivers, nil
}
