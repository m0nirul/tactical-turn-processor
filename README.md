# tactical-turn-processor

A Go library for defining and managing complex turn-based combat sequences and game state. It provides a robust, extensible framework for developers to implement detailed tactical combat systems in games, handling initiative, actions, and status effects without dictating game rendering.

## Features

*   Flexible initiative and turn order management
*   Action queueing and resolution system with custom action types
*   Configurable damage/healing calculation with modifiers and resistances
*   Status effect application, tracking, and duration management
*   Event-driven combat flow for integration with game logic

## Installation

To start using `tactical-turn-processor` in your Go project, you need to initialize a Go module (if you haven't already):

```bash
go mod init your/module/name
```

Then, add `tactical-turn-processor` as a dependency:

```bash
go get github.com/your-username/tactical-turn-processor@v0.1.0
```

Replace `github.com/your-username/tactical-turn-processor` with the actual repository path once published.

## Usage Example

Here's a basic example demonstrating how to initialize and use the turn processor. For a more detailed example, see `examples/simple_combat/main.go`.

```go
package main

import (
	"fmt"
	"log"
	"github.com/your-username/tactical-turn-processor"
)

func main() {
	processor, err := tacticalturnprocessor.NewProcessor(tacticalturnprocessor.Config{
		MaxTurns: 100,
	})
	if err != nil {
		log.Fatalf("Failed to create processor: %v", err)
	}

	fmt.Println("Tactical Turn Processor initialized.")
	// In a real game, you would add units, actions, and start the combat loop here.

	// Example: Adding a dummy unit
	processor.AddUnit(tacticalturnprocessor.Unit{
		ID: "player-1",
		Initiative: 10,
		Health: 100,
	})

	fmt.Printf("Current Turn: %d\n", processor.CurrentTurn())
}
```

To run the example located in `examples/simple_combat/`:

```bash
cd examples/simple_combat
go mod init example.com/simple_combat
go mod tidy
go run main.go
```

## Contributing

Contributions are welcome! Please refer to the [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
