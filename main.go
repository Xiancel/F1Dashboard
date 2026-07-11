package main

import (
	"F1Dashboard/internal/api"
	"fmt"
)

func main() {
	client := api.NewClient()
	d, err := client.GetDriverStandings("2026")
	if err != nil {
		return
	}
	for _, q := range d {
		fmt.Printf("%+v\n", q)
	}
}
