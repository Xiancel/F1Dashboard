package api

import (
	"F1Dashboard/internal/api/race"
	"F1Dashboard/internal/models"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

func (c *Client) GetRaces(season string) ([]models.Race, error) {
	url := fmt.Sprintf("%s/%s/races/?format=json", c.BaseURL, season)
	resp, err := c.Client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	var raceResp race.RaceResponce
	err = json.NewDecoder(resp.Body).Decode(&raceResp)
	if err != nil {
		return nil, err
	}
	if len(raceResp.MRData.RaceTable.Races) == 0 {
		return nil, fmt.Errorf("Races list empty")
	}

	var races []models.Race
	for _, r := range raceResp.MRData.RaceTable.Races {
		race, err := convert(r)
		if err != nil {
			return nil, err
		}
		races = append(races, race)
	}
	return races, nil
}

func (c *Client) GetNextRace() (models.Race, error) {
	url := fmt.Sprintf("%s/%s/next/races/?format=json", c.BaseURL, "current")
	resp, err := c.Client.Get(url)
	if err != nil {
		return models.Race{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return models.Race{}, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	var raceResp race.RaceResponce
	err = json.NewDecoder(resp.Body).Decode(&raceResp)
	if err != nil {
		return models.Race{}, err
	}

	nextRace := raceResp.MRData.RaceTable.Races[0]

	race, err := convert(nextRace)
	if err != nil {
		return models.Race{}, err
	}
	return race, nil
}

func convert(r race.Race) (models.Race, error) {
	round, err := strconv.Atoi(r.Round)
	if err != nil {
		return models.Race{}, err
	}
	date, err := time.Parse("2006-01-02T15:04:05Z", r.Date+"T"+r.Time)
	if err != nil {
		return models.Race{}, err
	}
	kyiv, _ := time.LoadLocation("Europe/Kyiv")
	date = date.In(kyiv)

	return models.Race{
		Round:     round,
		GrandPrix: r.RaceName,
		Country:   r.Circuit.Location.Country,
		Circuit:   r.Circuit.CircuitName,
		RaceDate:  date,
	}, nil
}
