package constructor

type ConstructorstandingResponse struct {
	MRData MRData `json:"MRData"`
}

type MRData struct {
	StandingsTable StandingsTable `json:"StandingsTable"`
}

type StandingsTable struct {
	StandingsLists []StandingsList `json:"StandingsLists"`
}

type StandingsList struct {
	ConstructorStandings []ConstructorStanding `json:"ConstructorStandings"`
}

type ConstructorStanding struct {
	Position    string      `json:"position"`
	Points      string      `json:"points"`
	Wins        string      `json:"wins"`
	Constructor Constructor `json:"Constructor"`
}

type Constructor struct {
	Name string `json:"name"`
}
