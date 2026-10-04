package app

import (
	"fmt"
	"strconv"
	"time"
)

func (a *App) Run() error {
	for {
		menu()

		fmt.Print("> ")
		var c int

		_, err := fmt.Scan(&c)
		if err != nil {
			return err
		}

		if err := a.choice(c); err != nil {
			return err
		}
	}
}

func menu() {
	fmt.Println("======================================")
	fmt.Println("         Formula 1 Dashboard")
	fmt.Println("======================================")

	fmt.Println("1. Driver standings")
	fmt.Println("2. Calendar")
	fmt.Println("3. Next Race")
	fmt.Println("4. Exit")
}

func (a *App) choice(choise int) error {
	season := strconv.Itoa(time.Now().Year())
	switch choise {
	case 1:
		drivers, err := a.client.GetDriverStandings(season)
		if err != nil {
			return err
		}
		for _, d := range drivers {
			fmt.Printf("%+v\n", d)
		}
	case 2:
		race, err := a.client.GetRaces(season)
		if err != nil {
			return err
		}
		for _, r := range race {
			fmt.Printf("%+v\n", r)
		}
	case 3:
		nextRace, err := a.client.GetNextRace()
		if err != nil {
			return err
		}
		fmt.Printf("\n%+v\n", nextRace)
	case 4:
		return fmt.Errorf("GG")
	default:
		fmt.Println("unknow command")
	}
	return nil
}
