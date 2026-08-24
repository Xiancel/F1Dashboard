package models

type RaceResult struct {
	RaceName  string
	Country   string
	CircuitID string

	Result []DriverResult
}

type DriverResult struct {
	Position int
	Name     string
	Team     string
	Points   float64
}
