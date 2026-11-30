package main

import (
	"github.com/kamiertop/ktm/internal/gui"
)

func main() {
	if err := gui.Run(); err != nil {
		panic(err)
	}
}
