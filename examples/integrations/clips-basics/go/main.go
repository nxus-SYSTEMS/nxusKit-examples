//go:build nxuskit

// Package main loads local CLIPS rules and classifies a dog and a batch of animals.
//
// Run from this directory with go run -tags nxuskit . after setting up the SDK.
// Use --verbose to see the facts and results, or --step to pause before each example.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/nxus-SYSTEMS/nxusKit/examples/shared/go/interactive"
	nxuskit "github.com/nxus-SYSTEMS/nxusKit/packages/nxuskit-go"
)

const rulesFile = "../../../shared/rules/animal-classification.clp"

func main() {
	if err := run(interactive.FromArgs()); err != nil {
		fmt.Fprintf(os.Stderr, "CLIPS execution failed: %v\n", err)
		os.Exit(1)
	}
}

func run(config *interactive.Config) error {
	fmt.Println("=== CLIPS Expert System Integration Demo ===")

	if config.StepPause("Loading the CLIPS rules...", []string{
		"Use an isolated CLIPS session and the shared animal classification rule file",
	}) == interactive.ActionQuit {
		fmt.Println("Exiting...")
		return nil
	}

	session, err := nxuskit.NewClipsSession()
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	defer session.Close()
	if err := session.LoadFile(rulesFile); err != nil {
		return fmt.Errorf("load %s: %w", rulesFile, err)
	}

	examples := []struct {
		title, explanation string
		facts              []string
	}{
		{
			title:       "Dog classification results",
			explanation: "Classify a warm-blooded animal with fur and a backbone",
			facts: []string{
				`(animal (name "Buddy") (has-backbone yes) (body-temperature warm)
				         (has-feathers no) (has-fur yes) (has-scales no)
				         (lives-in-water no) (can-fly no) (lays-eggs no))`,
			},
		},
		{
			title:       "Multiple animal results",
			explanation: "Classify Frog, Penguin, and Spider with the same rules",
			facts: []string{
				`(animal (name "Frog") (has-backbone yes) (body-temperature cold)
				         (has-feathers no) (has-fur no) (has-scales no)
				         (lives-in-water partial) (can-fly no) (lays-eggs yes))`,
				`(animal (name "Penguin") (has-backbone yes) (body-temperature warm)
				         (has-feathers yes) (has-fur no) (has-scales no)
				         (lives-in-water partial) (can-fly no) (lays-eggs yes))`,
				`(animal (name "Spider") (has-backbone no) (body-temperature cold)
				         (has-feathers no) (has-fur no) (has-scales no)
				         (lives-in-water no) (can-fly no) (lays-eggs yes))`,
			},
		},
	}
	for _, example := range examples {
		if config.StepPause(example.title, []string{example.explanation}) == interactive.ActionQuit {
			fmt.Println("Exiting...")
			return nil
		}
		if err := classify(session, config, example.title, example.facts); err != nil {
			return fmt.Errorf("%s: %w", example.title, err)
		}
	}

	fmt.Println("\n=== CLIPS Demo Complete ===")
	return nil
}

func classify(session *nxuskit.ClipsSession, config *interactive.Config, title string, facts []string) error {
	if err := session.Reset(); err != nil {
		return err
	}
	if config.Verbose {
		fmt.Fprintf(os.Stderr, "\n[CLIPS facts] %s\n%s\n", title, strings.Join(facts, "\n"))
	}
	for _, fact := range facts {
		// Native assertion keeps symbols such as warm and yes unquoted.
		if _, err := session.FactAssertString(fact); err != nil {
			return err
		}
	}

	fired, err := session.Run(-1)
	if err != nil {
		return err
	}
	conclusions, err := session.FactsByTemplate("classification")
	if err != nil {
		return err
	}
	if fired == 0 || len(conclusions) == 0 {
		return fmt.Errorf("no classification facts derived")
	}

	fmt.Printf("\n%s:\n  Rules fired: %d\n  Conclusions: %d\n", title, fired, len(conclusions))
	for _, conclusion := range conclusions {
		name, err := textSlot(session, conclusion, "animal-name", "string")
		if err != nil {
			return err
		}
		category, err := textSlot(session, conclusion, "category", "symbol")
		if err != nil {
			return err
		}
		fmt.Printf("  %s: %s\n", name, category)
	}
	return nil
}

func textSlot(session *nxuskit.ClipsSession, fact int64, slot, kind string) (string, error) {
	payload, err := session.FactGetSlot(fact, slot)
	if err != nil {
		return "", err
	}
	var value struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal([]byte(payload), &value); err != nil {
		return "", fmt.Errorf("decode %s: %w", slot, err)
	}
	if value.Type != kind || value.Value == "" {
		return "", fmt.Errorf("expected nonempty CLIPS %s in %s", kind, slot)
	}
	return value.Value, nil
}
