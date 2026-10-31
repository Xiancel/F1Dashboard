package app

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var reader *bufio.Reader = bufio.NewReader(os.Stdin)
var season = strconv.Itoa(time.Now().Year())

func getStrInput(prompt string) string {
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func getIntInput(prompt string) int {
	for {
		fmt.Print(prompt)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		//check spaces
		if strings.ContainsAny(input, " \t") {
			fmt.Println("\nInvalid Input: Enter without spaces.")
			return -1
		}

		//chech integer input
		var value int
		_, err := fmt.Sscanf(input, "%d", &value)
		if err != nil {
			fmt.Println("\nInvalid Input: Enter integer value.")
			continue
		}
		return value
	}
}

func (a *App) Run() error {
	for {
		ClearScreen()
		Menu()
		choice := getIntInput("> ")

		switch choice {
		case 1:
			if err := a.driverMenu(); err != nil {
				return err
			}
		case 2:
			if err := a.constructorMenu(); err != nil {
			}
		case 4:
			fmt.Println("Goodbye!")
			return nil
		default:
			fmt.Println("\nInvalid Choice.")
		}
	}
}

func (a *App) driverMenu() error {
	for {
		ClearScreen()
		DriverMenu()
		choice := getIntInput("> ")
		if choice == 4 {
			return nil
		}

		if err := a.driverChoice(choice); err != nil {
			fmt.Println("Error: ", err)
		}

		fmt.Println("\nPress Enter to continue...")
		reader.ReadString('\n')
	}
}

func (a *App) constructorMenu() error {
	for {
		ClearScreen()
		ConstructorMenu()
		choice := getIntInput("> ")
		if choice == 2 {
			return nil
		}

		if err := a.constructorChoice(choice); err != nil {
			fmt.Println("Error: ", err)
		}

		fmt.Println("\nPress Enter to continue...")
		reader.ReadString('\n')
	}
}

func (a *App) driverChoice(choice int) error {
	switch choice {
	case 1:
		return a.outputDriverStanding(season)
	case 2:
		fmt.Println("Input Driver: ")
		driverID := getStrInput("> ")
		return a.outputDriverInfo(driverID)
	case 3:
		fmt.Println("Input Driver: ")
		driverID := getStrInput("> ")
		return a.outputDriverCareerStats(driverID)
	case 4:
		return nil
	default:
		fmt.Println("Invalid choice")
		return nil
	}
}
func (a *App) constructorChoice(choice int) error {
	switch choice {
	case 1:
		return a.outputConstructorStandings(season)
	case 2:
		return nil
	default:
		fmt.Println("Invalid choice")
		return nil
	}
}
