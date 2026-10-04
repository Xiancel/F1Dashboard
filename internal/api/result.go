package api

import (
	result_response "F1Dashboard/internal/api/result_responses"
	"F1Dashboard/internal/models"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

func (c *Client) GetRaceResult(RaceNumber string) (models.RaceResult, error) {
	url := fmt.Sprintf("%s/current/%s/results/?format=json", c.BaseURL, RaceNumber)
	resp, err := c.Client.Get(url)
	if err != nil {
		return models.RaceResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return models.RaceResult{}, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	var resultRaceResp result_response.RaceResultResponse
	err = json.NewDecoder(resp.Body).Decode(&resultRaceResp)
	if err != nil {
		return models.RaceResult{}, err
	}
	if len(resultRaceResp.MRData.RaceTable.Races) == 0 {
		return models.RaceResult{}, fmt.Errorf("Races list empty")
	}

	races := resultRaceResp.MRData.RaceTable.Races
	if len(races) == 0 {
		return models.RaceResult{}, fmt.Errorf("races list empty")
	}
	race := races[0]
	result := models.RaceResult{
		RaceName:  race.RaceName,
		Country:   race.Circuit.Location.Country,
		CircuitID: race.Circuit.CircuitID,
	}

	for _, r := range race.Results {
		position, err := strconv.Atoi(r.Position)
		if err != nil {
			return models.RaceResult{}, err
		}
		points, err := strconv.ParseFloat(r.Points, 64)
		if err != nil {
			return models.RaceResult{}, err
		}
		driver := models.DriverResult{
			Position: position,
			Name:     r.Driver.GivenName + " " + r.Driver.FamilyName,
			Points:   points,
			Team:     r.Constructor.Name,
		}

		result.Result = append(result.Result, driver)
	}
	return result, nil
}
