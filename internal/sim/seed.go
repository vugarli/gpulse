package sim

import (
	"hash/fnv"
	"math/rand/v2"
)

func newRNG(master uint64, index int, stage string) *rand.Rand {
	s1 := splitmix64(master ^ uint64(index)*0x9E3779B97F4A7C15)
	s2 := splitmix64(s1 ^ hashString(stage))
	return rand.New(rand.NewPCG(s1, s2))
}

func hashString(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

func splitmix64(x uint64) uint64 {
	x += 0x9E3779B97F4A7C15
	x = (x ^ (x >> 30)) * 0xBF58476D1CE4E5B9
	x = (x ^ (x >> 27)) * 0x94D049BB133111EB
	return x ^ (x >> 31)
}
