package server

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"sync/atomic"
)

// Keep 15-character job IDs. Seven base-62 digits identify the server and
// five count jobs of one kind. Start each process at a random generation.
const generationRange = 62 * 62 * 62 * 62 * 62 * 62 * 62

var nextGeneration atomic.Uint64

func init() {
	var seed [8]byte
	rand.Read(seed[:])
	nextGeneration.Store(binary.BigEndian.Uint64(seed[:]) % generationRange)
}

func newGeneration() uint64 {
	return nextGeneration.Add(1)%(generationRange-1) + 1
}

func (s *Server) localJobID(prefix string, n int) string {
	if s.generation == 0 {
		return fmt.Sprintf("%s%012d", prefix, n)
	}
	const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	var id [12]byte
	for i, x := 11, uint64(n); i >= 0; i-- {
		if i == 6 {
			x = s.generation
		}
		id[i] = letters[x%62]
		x /= 62
	}
	return prefix + string(id[:])
}

func queryLocatorPrefix(generation uint64) string {
	if generation == 0 {
		return localQueryLocatorPrefix
	}
	return fmt.Sprintf("%s%013d", localQueryLocatorPrefix, generation)
}
