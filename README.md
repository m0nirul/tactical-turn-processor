# tactical-turn-processor

A Go library for defining and managing complex turn-based combat sequences and game state.

## Features

-   **Flexible Initiative and Turn Order Management**: Define custom initiative systems and dynamically manage the turn order of combatants.
-   **Action Queueing and Resolution System**: Queue and resolve various action types (e.g., attacks, spells, item usage) with customizable execution logic.
-   **Configurable Damage/Healing Calculation**: Implement complex damage and healing formulas with support for modifiers, resistances, and vulnerabilities.
-   **Status Effect Management**: Apply, track, and manage the duration and effects of various status conditions (buffs, debuffs, DoT, HoT).
-   **Event-Driven Combat Flow**: Integrate seamlessly with your game logic through a robust event system for combat phases, actions, and state changes.
-   **Extensible Design**: Easily extend the library with custom combatant types, action definitions, and effect handlers.

## Installation

```bash
go get github.com/your-username/tactical-turn-processor
```

## Usage Example

This example demonstrates a basic combat scenario using the `tactical-turn-processor`.

```go
package main

import (
	"fmt"
	"log"
	"github.com/your-username/tactical-turn-processor"
)

// Combatant represents a participant in combat
type SimpleCombatant struct {
	ID     string
	Name   string
	Health int
	Speed  int // Used for initiative
}

func (sc *SimpleCombatant) GetID() string         { return sc.ID }
func (sc *SimpleCombatant) GetName() string       { return sc.Name }
func (sc *SimpleCombatant) GetInitiative() int    { return sc.Speed }
func (sc *SimpleCombatant) TakeDamage(amount int) {
	sc.Health -= amount
	if sc.Health < 0 { sc.Health = 0 }
	fmt.Printf("%s took %d damage. Current Health: %d\n", sc.Name, amount, sc.Health)
}
func (sc *SimpleCombatant) Heal(amount int) {
	sc.Health += amount
	fmt.Printf("%s healed %d health. Current Health: %d\n", sc.Name, amount, sc.Health)
}
func (sc *SimpleCombatant) IsAlive() bool {
	return sc.Health > 0
}

// SimpleAttackAction represents a basic attack action
type SimpleAttackAction struct {
	SourceID string
	TargetID string
	Damage   int
}

func (sa *SimpleAttackAction) GetSourceID() string { return sa.SourceID }
func (sa *SimpleAttackAction) GetTargetID() string { return sa.TargetID }
func (sa *SimpleAttackAction) GetType() string     { return "Attack" }
func (sa *SimpleAttackAction) Execute(p *processor.TurnProcessor) error {
	source, err := p.GetCombatant(sa.SourceID)
	if err != nil { return err }
	target, err := p.GetCombatant(sa.TargetID)
	if err != nil { return err }

	if !source.IsAlive() {
		return fmt.Errorf("source %s is not alive", source.GetID())
	}

	target.TakeDamage(sa.Damage)

	if !target.IsAlive() {
		fmt.Printf("%s has been defeated!\n", target.GetName())
		p.RemoveCombatant(target.GetID()) // Remove defeated combatant
	}

	p.EmitEvent(processor.NewActionEvent(sa.SourceID, sa.TargetID, "Attack", fmt.Sprintf("%s attacked %s for %d damage", source.GetName(), target.GetName(), sa.Damage)))

	return nil
}

func main() {
	// Initialize the turn processor
	p := processor.NewTurnProcessor()

	// Create combatants
	player := &SimpleCombatant{ID: "player-1", Name: "Hero", Health: 100, Speed: 10}
	enemy := &SimpleCombatant{ID: "enemy-1", Name: "Goblin", Health: 50, Speed: 8}

	// Add combatants to the processor
	p.AddCombatant(player)
	p.AddCombatant(enemy)

	// Register an event handler (optional, but good for game logic integration)
	p.RegisterEventHandler(func(event processor.Event) {
		fmt.Printf("EVENT: [%s] %s\n", event.GetType(), event.GetMessage())
	})

	fmt.Println("--- Combat Start ---")

	// Main combat loop
	for p.CombatantsCount() > 1 {
		currentTurnCombatant, err := p.GetNextCombatantInTurnOrder()
		if err != nil {
			log.Fatalf("Failed to get next combatant: %v", err)
		}

		fmt.Printf("\n--- %s's Turn (Health: %d) ---\n", currentTurnCombatant.GetName(), currentTurnCombatant.(*SimpleCombatant).Health)

		if currentTurnCombatant.GetID() == player.GetID() {
			// Player attacks enemy
			if p.CombatantExists(enemy.GetID()) {
				action := &SimpleAttackAction{SourceID: player.GetID(), TargetID: enemy.GetID(), Damage: 20}
				p.EnqueueAction(action)
			} else {
				fmt.Println("No enemy to attack.")
			}
		} else if currentTurnCombatant.GetID() == enemy.GetID() {
			// Enemy attacks player
			if p.CombatantExists(player.GetID()) {
				action := &SimpleAttackAction{SourceID: enemy.GetID(), TargetID: player.GetID(), Damage: 15}
				p.EnqueueAction(action)
			} else {
				fmt.Println("No player to attack.")
			}
		}

		// Resolve all actions queued for this turn
		err = p.ResolveTurnActions()
		if err != nil {
			log.Printf("Error resolving turn actions: %v\n", err)
		}

		// Advance to next turn (this typically happens after all actions are resolved)
		p.AdvanceTurn()

		if p.CombatantsCount() <= 1 {
			break // Combat ends if only one or zero combatants remain
		}
	}

	fmt.Println("\n--- Combat End ---")

	if p.CombatantExists(player.GetID()) {
		fmt.Printf("Hero wins with %d health remaining!\n", player.Health)
	} else if p.CombatantExists(enemy.GetID()) {
		fmt.Printf("Goblin wins with %d health remaining!\n", enemy.Health)
	} else {
		fmt.Println("It's a draw or all combatants defeated!")
	}
}
```

## Contributing

Contributions are welcome! Please feel free to open issues or submit pull requests.

## License

This project is licensed under the MIT License - see the `LICENSE` file for details.
