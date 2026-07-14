package models

import "time"

type Race struct {
	Round     int
	GrandPrix string
	Country   string

	RaceDate time.Time
}
