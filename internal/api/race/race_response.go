package race

type RaceResponce struct {
	MRData MRData `json:"MRData"`
}

type MRData struct {
	RaceTable RaceTable `json:"RaceTable"`
}

type RaceTable struct {
	Races []Race `json:"Races"`
}

type Race struct {
	Round    string  `json:"round"`
	RaceName string  `json:"raceName"`
	Time     string  `json:"time"`
	Date     string  `json:"date"`
	Circuit  Circuit `json:"Circuit"`
}

type Circuit struct {
	CircuitName string   `json:"circuitName"`
	Location    Location `json:"Location"`
}

type Location struct {
	Country string `json:"country"`
}
