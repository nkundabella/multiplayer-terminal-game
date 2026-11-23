package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestFullView(t *testing.T) {
	m := model{
		state: CombatState{
			P1: &Fighter{
				Name:   "P1",
				HP:     100,
				Shield: 100,
				Pos:    6,
			},
			P2: &Fighter{
				Name:   "P2",
				HP:     100,
				Shield: 100,
				Pos:    56,
			},
		},
		termWidth: 80,
	}
	rendered := m.View()
	fmt.Println("--- START RENDER ---")
	fmt.Println(rendered)
	fmt.Println("--- END RENDER ---")
	for i, line := range strings.Split(rendered, "\n") {
		if strings.Contains(line, "████") {
			fmt.Printf("Line %d (len %d): %s\n", i, len([]rune(line)), line)
		}
	}
}
