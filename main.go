package main

import (
	"F1Dashboard/internal/api"
	"fmt"
)

func main() {
	client := api.NewClient()
	// d, err := client.GetDriverStandings("2026")
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	// for _, q := range d {
	// 	fmt.Printf("%+v\n", q)
	// }

	r, err := client.GetRaces("2026")
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, q := range r {
		fmt.Printf("%+v\n", q)
	}

	nr, err := client.GetNextRace()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("\n%+v\n", nr)
}
