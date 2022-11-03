package tacticalturnprocessor

import (
	"errors"
	"fmt"
	"sync"
)

// Error definitions for the processor.
var (
	ErrProcessorNotInitialized = errors.New("processor not initialized")
	ErrInvalidTurnNumber       = errors.New("invalid turn number")
	ErrUnitNotFound            = errors.New("unit not found")
)

// Config holds configuration parameters for the turn processor.
type Config struct {
	MaxTurns int // Maximum number of turns before combat ends automatically.
	// Add more configuration options as needed, e.g., default initiative order, etc.
}

// Unit represents a combatant in the tactical system.
type Unit struct {
	ID         string
	Initiative int
	Health     int
	// Add more unit specific stats like attack, defense, status effects, etc.
}

// Action represents a single action performed by a unit.
type Action interface {
	Execute(p *Processor) error
	// Add methods for cost, target validation, etc.
}

// Processor manages the state and flow of a turn-based combat.
type Processor struct {
	mu          sync.RWMutex
	config      Config
	currentTurn int
	units       map[string]*Unit
	turnOrder   []string // Ordered list of unit IDs for the current turn
	actionQueue []Action
	// Add more fields for status effects, event handlers, etc.
}

// NewProcessor creates and initializes a new combat processor.
func NewProcessor(cfg Config) (*Processor, error) {
	if cfg.MaxTurns <= 0 {
		return nil, fmt.Errorf("max turns must be positive: %w", ErrInvalidTurnNumber)
	}

	p := &Processor{
		config:      cfg,
		currentTurn: 0,
		units:       make(map[string]*Unit),
		actionQueue: make([]Action, 0),
		turnOrder:   make([]string, 0),
	}

	return p, nil
}

// AddUnit adds a unit to the combat processor.
func (p *Processor) AddUnit(unit Unit) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, exists := p.units[unit.ID]; exists {
		return fmt.Errorf("unit with ID '%s' already exists", unit.ID)
	}

	p.units[unit.ID] = &unit
	// Re-calculate turn order if necessary or queue for next turn's calculation
	return nil
}

// GetUnit retrieves a unit by its ID.
func (p *Processor) GetUnit(unitID string) (*Unit, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	unit, exists := p.units[unitID]
	if !exists {
		return nil, fmt.Errorf("unit '%s': %w", unitID, ErrUnitNotFound)
	}
	return unit, nil
}

// CurrentTurn returns the current turn number.
func (p *Processor) CurrentTurn() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.currentTurn
}

// AdvanceTurn processes the current turn's actions and moves to the next turn.
func (p *Processor) AdvanceTurn() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.currentTurn >= p.config.MaxTurns {
		return fmt.Errorf("maximum turns (%d) reached, combat concluded", p.config.MaxTurns)
	}

	p.currentTurn++
	// TODO: Implement initiative calculation, action processing, status effect updates.
	// For this initial example, we just process the action queue directly.
	fmt.Printf("Processing turn %d...\n", p.currentTurn)

	// Resolve all queued actions for this turn.
	for _, action := range p.actionQueue {
		if err := action.Execute(p); err != nil {
			// Log or handle action execution errors
			fmt.Printf("Error executing action: %v\n", err)
		}
	}

	p.actionQueue = []Action{} // Clear queue for next turn

	// Additional steps for a full turn:
	// 1. Determine turn order based on initiative.
	// 2. For each unit in turn order, allow them to queue actions (external input).
	// 3. Resolve all queued actions (done above).
	// 4. Update status effects, apply DOT/HOT, check for duration expiry.
	// 5. Check for combat end conditions (e.g., all enemies defeated, player defeated).
	return nil
}

// EnqueueAction adds an action to be resolved this turn.
func (p *Processor) EnqueueAction(action Action) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.actionQueue = append(p.actionQueue, action)
}

// TODO: Implement methods for:
// - CalculateInitiativeOrder()
// - ResolveActions()
// - ApplyStatusEffect(unitID string, effect StatusEffect)
// - CalculateDamage(attacker, target *Unit, baseDamage int, damageType DamageType) int
// - Event system for external game integration.

// Example: Basic attack action (would typically be in its own file if complex)
type BasicAttackAction struct {
	AttackerID string
	TargetID   string	
	Damage     int
}

func (a *BasicAttackAction) Execute(p *Processor) error {
	// In a real scenario, retrieve attacker and target units, calculate damage
	// considering stats, resistances, etc. For now, a simple direct damage.

	target, err := p.GetUnit(a.TargetID)
	if err != nil {
		return fmt.Errorf("attack target '%s' not found: %w", a.TargetID, err)
	}

	fmt.Printf("Unit %s attacks unit %s for %d damage! (Target Health: %d -> %d)\n", 
		a.AttackerID, a.TargetID, a.Damage, target.Health, target.Health-a.Damage)
	
	target.Health -= a.Damage

	return nil
}
