package main

import (
	"fmt"
	"os"

	"github.com/christopher-tucker/mpp/internal/coordinator"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: mpp <query>\n  example: mpp 'SELECT AVG(Battery) WHERE Status=Active'\n")
		os.Exit(2)
	}

	q := os.Args[1]

	plan, err := coordinator.ParseQuery(q)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mpp: %v\n", err)
		os.Exit(1)
	}

	result, err := coordinator.Run(plan, coordinator.DefaultSegmentPaths)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mpp: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("%.6f\n", result)
}
