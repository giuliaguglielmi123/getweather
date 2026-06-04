package main

import (
	"fmt"
	"os"
	"suncheck/weather"
)

func main() {
	q := "Milan"

	if len(os.Args) >= 2 {
		q = os.Args[1]
	}

	w, err := weather.Fetch(q)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	weather.Display(w)
}
