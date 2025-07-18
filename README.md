# tactical-turn-processor

A Go library designed for building robust and flexible turn-based combat systems and managing complex game states. This library provides a structured approach to handling common challenges in turn-based games, such as initiative tracking, action resolution, damage calculation, and status effect management.

## Features

*   **Flexible Initiative and Turn Order Management**: Define and manage complex turn sequences, including round-based systems, initiative rolls, and custom turn orders.
*   **Action Queueing and Resolution System**: Implement various combat actions (attacks, spells, items) through a customizable action queue, with a clear resolution mechanism.
*   **Configurable Damage/Healing Calculation**: Handle damage and healing calculations with support for modifiers, resistances, vulnerabilities, and critical hits.
*   **Status Effect Management**: Apply, track, and manage status effects (buffs, debuffs) with customizable durations and effects on game entities.
*   **Event-Driven Combat Flow**: Integrate seamlessly with your game logic using an event-driven system, allowing for custom triggers and reactions throughout the combat lifecycle.

## Installation

To use `tactical-turn-processor` in your Go project, simply run:

```bash
go get github.com/your-username/tactical-turn-processor
```

*(Note: Replace `your-username` with the actual GitHub username/organization once published.)*

## Quick Start

Below is a basic outline of how you might use the library. For a complete example, see `examples/simple_combat/main.go`.

```go
package main

import (
	"fmt"
	"github.com/your-username/tactical-turn-processor"
)

func main() {
	// Initialize a new combat processor
	processor := processor.NewCombatProcessor()

	// Define combatants (e.g., player character, enemy)
	// combatantA := processor.NewCombatant("Hero", 100, 10)
	// combatantB := processor.NewCombatant("Goblin", 50, 5)

	// Add combatants to the processor
	// processor.AddCombatant(combatantA)
	// processor.AddCombatant(combatantB)

	// Set up turn order (e.g., by initiative)
	// processor.SortInitiative()

	// Process turns
	// for !processor.IsCombatOver() {
	// 	currentCombatant := processor.NextTurn()
	// 	if currentCombatant == nil {
	// 		break // Combat might be over or no more turns
	// 	}

	// 	fmt.Printf("\nIt's %s's turn!\n", currentCombatant.Name)

	// 	// Example action: currentCombatant attacks another random combatant
	// 	// target := processor.GetRandomOpponent(currentCombatant)
	// 	// if target != nil {
	// 	// 	action := processor.NewAttackAction(currentCombatant, target, currentCombatant.AttackPower)
	// 	// 	processor.QueueAction(action)
	// 	// 	processor.ResolveActions()
	// 	// 	fmt.Printf("%s attacks %s! %s's HP: %d\n", currentCombatant.Name, target.Name, target.Name, target.CurrentHP)
	// 	// }

	// 	// Check for combat end conditions after actions
	// 	if processor.IsCombatOver() {
	// 		fmt.Println("Combat has ended!")
	// 		break
	// 	}
	// }

	fmt.Println("The tactical turn processor is ready for your combat system!")
}
```

## Examples

A more comprehensive example demonstrating character creation, turn processing, and basic actions can be found at `examples/simple_combat/main.go`.

## Contributing

Contributions are welcome! Please feel free to open issues or submit pull requests. See `CONTRIBUTING.md` (planned) for more details.
