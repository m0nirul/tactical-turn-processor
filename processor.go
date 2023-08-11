package processor

import (
	"fmt"
)

// Combatant represents an entity participating in combat.
type Combatant struct {
	ID         string
	Name       string
	Initiative int
	// Add more combatant-specific fields here (e.g., HP, stats, status effects)
}

// TurnProcessor manages the state and flow of a turn-based combat.
type TurnProcessor struct {
	combatants map[string]*Combatant // Stores all combatants by their ID
	turnOrder  []string              // Ordered list of combatant IDs for the current turn
	currentTurn int                 // The current turn number
	activeCombatantID string        // ID of the combatant whose turn it currently is
	// Add more fields for action queue, event system, etc.
}

// NewTurnProcessor creates and returns a new initialized TurnProcessor.
// This ensures that internal maps are properly allocated to prevent nil panics.
func NewTurnProcessor() *TurnProcessor {
	return &TurnProcessor{
		combatants:  make(map[string]*Combatant),
		turnOrder:   []string{},
		currentTurn: 0,
	}
}

// AddCombatant adds a new combatant to the processor.
// It returns an error if a combatant with the same ID already exists.
func (tp *TurnProcessor) AddCombatant(c *Combatant) error {
	// Defensive check: ensure the map is initialized even if NewTurnProcessor wasn't used.
	// This prevents a panic if a TurnProcessor struct is zero-initialized directly.
	if tp.combatants == nil {
		tp.combatants = make(map[string]*Combatant)
	}

	if _, exists := tp.combatants[c.ID]; exists {
		return fmt.Errorf("combatant with ID '%s' already exists", c.ID)
	}
	
	tp.combatants[c.ID] = c
	// Future: Rebuild turn order, or mark for turn order rebuild
	return nil
}

// GetCombatant retrieves a combatant by their ID.
// It returns the combatant and nil, or nil and an error if not found.
func (tp *TurnProcessor) GetCombatant(id string) (*Combatant, error) {
	// Defensive check: if the map is nil, no combatants can exist.
	if tp.combatants == nil {
		return nil, fmt.Errorf("combatant with ID '%s' not found (processor internal map not initialized)", id)
	}

	c, ok := tp.combatants[id]
	if !ok {
		return nil, fmt.Errorf("combatant with ID '%s' not found", id)
	}
	return c, nil
}
