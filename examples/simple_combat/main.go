package main

import (
	"fmt"
	"log"
	"github.com/your-username/tactical-turn-processor"
)

func main() {
	fmt.Println("--- Simple Combat Example ---")

	// 1. Initialize the combat processor
	cfg := tacticalturnprocessor.Config{
		MaxTurns: 5,
	}
	processor, err := tacticalturnprocessor.NewProcessor(cfg)
	if err != nil {
		log.Fatalf("Failed to create processor: %v", err)
	}
	fmt.Printf("Processor initialized with MaxTurns: %d\n", cfg.MaxTurns)

	// 2. Add units to the combat
	playerUnit := tacticalturnprocessor.Unit{
		ID:         "player-hero",
		Initiative: 15,
		Health:     100,
	}
	monsterUnit := tacticalturnprocessor.Unit{
		ID:         "goblin-grunt",
		Initiative: 10,
		Health:     50,
	}

	if err := processor.AddUnit(playerUnit); err != nil {
		log.Fatalf("Failed to add player unit: %v", err)
	}
	if err := processor.AddUnit(monsterUnit); err != nil {
		log.Fatalf("Failed to add monster unit: %v", err)
	}
	fmt.Println("Units added: Player Hero, Goblin Grunt")

	// 3. Simulate a few turns
	for processor.CurrentTurn() < processor.config.MaxTurns {
		// currentTurn will be 1-indexed for display, as AdvanceTurn increments first
		turnToProcess := processor.CurrentTurn() + 1 
		fmt.Printf("\n--- Turn %d ---\n", turnToProcess)

		// Example: Player attacks Goblin on turn 1
		if turnToProcess == 1 {
			attackAction := &tacticalturnprocessor.BasicAttackAction{
				AttackerID: playerUnit.ID,
				TargetID:   monsterUnit.ID,
				Damage:     25,
			}
			processor.EnqueueAction(attackAction)
		}

		// Example: Goblin attacks Player on turn 2
		if turnToProcess == 2 {
			attackAction := &tacticalturnprocessor.BasicAttackAction{
				AttackerID: monsterUnit.ID,
				TargetID:   playerUnit.ID,
				Damage:     15,
			}
			processor.EnqueueAction(attackAction)
		}

		// Process turn and resolve actions
		err = processor.AdvanceTurn()
		if err != nil {
			log.Printf("Combat ended: %v", err) // This might be "max turns reached" or unit death
			break
		}

		// Display current state (simplified)
		player, _ := processor.GetUnit(playerUnit.ID)
		monster, _ := processor.GetUnit(monsterUnit.ID)
		fmt.Printf("Current State -> Player Health: %d, Goblin Health: %d\n", player.Health, monster.Health)

		// Simple check for combat end condition based on health
		if player.Health <= 0 {
			fmt.Println("Player Hero defeated! Game Over.")
			break
		}
		if monster.Health <= 0 {
			fmt.Println("Goblin Grunt defeated! You win!")
			break
		}
	}

	fmt.Println("\n--- Combat Simulation Finished ---")
}
