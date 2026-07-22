package app

import "F1Dashboard/internal/api"

type App struct {
	client *api.Client
}

func NewApp() *App {
	return &App{
		client: api.NewClient(),
	}
}
