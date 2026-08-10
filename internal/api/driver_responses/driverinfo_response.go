package driver_responses

type DriverResponse struct {
	MRData DriverMRData `json:"MRData"`
}

type DriverMRData struct {
	DriverTable DriverTable `json:"DriverTable"`
}

type DriverTable struct {
	Drivers []Drivers `json:"Drivers"`
}

type Drivers struct {
	DriverID    string `json:"driverId"`
	Number      string `json:"permanentNumber"`
	Code        string `json:"code"`
	GivenName   string `json:"givenName"`
	FamilyName  string `json:"familyName"`
	DateOfBirth string `json:"dateOfBirth"`
	Nationality string `json:"nationality"`
}
