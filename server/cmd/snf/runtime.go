package main

import (
	"math/rand/v2"
	"time"
)

type gameRuntime struct {
	now  func() time.Time
	seed func() uint32
}

func liveRuntime() gameRuntime {
	return gameRuntime{now: time.Now, seed: rand.Uint32}
}

type resolvedEncounter struct {
	encounterResult
	At time.Time
}

func (runtime gameRuntime) resolve(route string, light int) resolvedEncounter {
	return resolvedEncounter{encounter(route, runtime.seed(), light), runtime.now().UTC()}
}
