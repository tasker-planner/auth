package main

import "github.com/tasker-planner/auth/internal/app"

func main() {
	err := app.Run()
	if err != nil {
		panic(err)
	}
}
