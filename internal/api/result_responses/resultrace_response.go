package result_response

type RaceResultResponse struct {
	MRData RaceResultMRData `json:"MRData"`
}

type RaceResultMRData struct {
	RaceTable RaceTable `json:"RaceTable"`
}

type RaceTable struct {
	Races []Race `json:"Races"`
}

type Race struct {
	RaceName string   `json:"raceName"`
	Circuit  Circuit  `json:"Circuit"`
	Results  []Result `json:"Results"`
}

type Circuit struct {
	CircuitID string   `json:"circuitId"`
	Location  Location `json:"Location"`
}

type Location struct {
	Locality string `json:"locality"`
	Country  string `json:"country"`
}

type Result struct {
	Number      string      `json:"number"`
	Position    string      `json:"position"`
	Points      string      `json:"points"`
	Driver      Driver      `json:"Driver"`
	Constructor Constructor `json:"Constructor"`
}

type Constructor struct {
	ConstructorID string `json:"constructorId"`
	Name          string `json:"name"`
}
type Driver struct {
	DriverID        string `json:"driverId"`
	PermanentNumber string `json:"permanentNumber"`
	Code            string `json:"code"`
	GivenName       string `json:"givenName"`
	FamilyName      string `json:"familyName"`
	DateOfBrith     string `json:"dateOfBirth"`
	Nationality     string `json:"nationality"`
}
