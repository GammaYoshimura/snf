package main

import (
	"slices"
	"testing"
)

func TestEncounterMatchesDemo(t *testing.T) {
	for _, sample := range []struct {
		seed   uint32
		won    bool
		events []string
	}{
		{3, true, []string{
			"Intercambio 1: avanzas 0. Progreso 0/8.",
			"Intercambio 2: avanzas 2. Progreso 2/8.",
			"Intercambio 3: avanzas 3. Progreso 5/8.",
			"Intercambio 4: avanzas 3. Progreso 8/8.",
		}},
		{0, false, []string{
			"Intercambio 1: avanzas 0. Progreso 0/8.",
			"Intercambio 2: avanzas 1. Progreso 1/8.",
			"Intercambio 3: avanzas 3. Progreso 4/8.",
			"Intercambio 4: avanzas 2. Progreso 6/8.",
			"Intercambio 5: avanzas 1. Progreso 7/8.",
		}},
	} {
		got := encounter("farol", sample.seed, 0)
		if got.Won != sample.won || !slices.Equal(got.Events, sample.events) {
			t.Errorf("seed %d: %+v", sample.seed, got)
		}
	}
}
