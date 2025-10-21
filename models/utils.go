package models

import (
	"fmt"
	"math/rand"
)

// Helper function to generate a simple mock UUID string
func generateID() string {
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		rand.Uint32(), rand.Uint32(), rand.Uint32(), rand.Uint32(), rand.Uint32())
}

// Helper function to pick a random element from a string slice
func pickRandom(arr []string) string {
	return arr[rand.Intn(len(arr))]
}
