package driver_responses

type DriverCareerStatsResponse struct {
	MRData DriverCareerMRData `json:"MRData"`
}

type DriverCareerMRData struct {
	Total string `json:"Total"`
}
