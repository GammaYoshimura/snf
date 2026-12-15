package main

import "fmt"

type encounterResult struct {
	Events []string
	Won    bool
}

func encounter(route string, seed uint32, light int) encounterResult {
	target := 10
	if route == "farol" {
		target = 8
	}
	progress := 0
	var events []string
	for turn := 1; turn <= 5 && progress < target; turn++ {
		seed = seed*1664525 + 1013904223
		gain := int(seed>>30) + light
		progress += gain
		events = append(events, fmt.Sprintf("Intercambio %d: avanzas %d. Progreso %d/%d.", turn, gain, progress, target))
	}
	return encounterResult{Events: events, Won: progress >= target}
}
