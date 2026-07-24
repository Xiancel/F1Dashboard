package api

import (
	"F1Dashboard/internal/api/constructor"
	"F1Dashboard/internal/models"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

func (c *Client) GetConstructorStandings(season string) ([]models.Constructor, error) {
	url := fmt.Sprintf("%s/%s/constructorstandings/?format=json", c.BaseURL, season)

	resp, err := c.Client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	var constructorResp constructor.ConstructorstandingResponse
	if err = json.NewDecoder(resp.Body).Decode(&constructorResp); err != nil {
		return nil, err
	}
	if len(constructorResp.MRData.StandingsTable.StandingsLists) == 0 {
		return nil, fmt.Errorf("Constructor List Empty")
	}

	standings := constructorResp.MRData.StandingsTable.StandingsLists[0]

	var constructors []models.Constructor
	for _, cons := range standings.ConstructorStandings {
		position, err := strconv.Atoi(cons.Position)
		if err != nil {
			return nil, err
		}
		points, err := strconv.ParseFloat(cons.Points, 64)
		if err != nil {
			return nil, err
		}
		win, err := strconv.Atoi(cons.Wins)
		if err != nil {
			return nil, err
		}
		constructor := models.Constructor{
			Position: position,
			Name:     cons.Constructor.Name,
			Points:   points,
			Wins:     win,
		}
		constructors = append(constructors, constructor)
	}
	return constructors, nil
}
