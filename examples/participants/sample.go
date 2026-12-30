package main

import (
	_ "embed"
	"fmt"
)

//go:embed participants.csv
var sample []byte

// Both search benchmarks use the same alternating matches. Sorting by
// name puts the first record at the far end of both filtered views.
func sampleRoster(count int) roster {
	rows := make(roster, count)
	for i := range rows {
		team := "Север"
		if i%2 != 0 {
			team = "Самара"
		}
		rows[i] = participant{ID: i + 1, Name: fmt.Sprintf("Игрок %05d", count-i), Team: team, Score: i % 101}
	}
	return rows
}
