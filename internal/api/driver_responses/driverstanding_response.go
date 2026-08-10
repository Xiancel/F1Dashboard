package driver_responses

type DriverstandingsResponse struct {
	MRData DriverStandingMRData `json:"MRData"`
}

type DriverStandingMRData struct {
	StandingsTable StandingsTable `json:"StandingsTable"`
}

type StandingsTable struct {
	StandingsLists []StandingsList `json:"StandingsLists"`
}

type StandingsList struct {
	DriverStandings []DriverStanding `json:"DriverStandings"`
}

type DriverStanding struct {
	Position     string        `json:"position"`
	Points       string        `json:"points"`
	Driver       DriverInfo    `json:"Driver"`
	Constructors []Constructor `json:"Constructors"`
}

type DriverInfo struct {
	GivenName  string `json:"givenName"`
	FamilyName string `json:"familyName"`
}

type Constructor struct {
	Name string `json:"name"`
}
