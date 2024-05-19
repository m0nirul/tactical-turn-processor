package processor

import (
	"fmt"
)

// Combatant represents an entity participating in combat.
// It includes basic attributes necessary for turn management and action execution.
type Combatant struct {
	ID         string
	Name       string
	Initiative int // Used for determining turn order
	// Add more attributes as features are developed, e.g., Health, Mana, Stats, StatusEffects
}

// Action defines the interface for any action that can be performed in combat.
// All concrete actions (e.g., AttackAction, HealAction) must implement this interface.
type Action interface {
	ID() string          // Unique identifier for this specific action instance
	InvokerID() string   // The ID of the combatant performing this action
	Type() string        // A string identifier for the action type (e.g., "Attack", "Heal", "Defend")
	TargetIDs() []string // The IDs of combatants targeted by this action
	Execute(p *Processor) error // Executes the action, modifying the processor state.
}

// BasicAction is a concrete, simple implementation of the Action interface.
// It serves as a template or a placeholder for more complex action types.
type BasicAction struct {
	ActionID_   string
	InvokerID_  string
	ActionType_ string
	TargetIDs_  []string
	// Add any action-specific data here, e.g., DamageAmount, HealAmount, SkillID
	Message string // A simple message for demonstration
}

// ID returns the unique ID of the basic action.
func (a *BasicAction) ID() string { return a.ActionID_ }

// InvokerID returns the ID of the combatant who initiated this action.
func (a *BasicAction) InvokerID() string { return a.InvokerID_ }

// Type returns the category of this action (e.g., "Move", "Attack").
func (a *BasicAction) Type() string { return a.ActionType_ }

// TargetIDs returns the IDs of the combatants this action is directed at.
func (a *BasicAction) TargetIDs() []string { return a.TargetIDs_ }

// Execute performs the basic action. For now, it just prints a message.
// In a real game, this would contain the core game logic for the action.
func (a *BasicAction) Execute(p *Processor) error {
	invoker, ok := p.Combatants[a.InvokerID_]
	if !ok {
		return fmt.Errorf("action '%s': invoker '%s' not found", a.ActionID_, a.InvokerID_)
	}

	targetNames := []string{}
	for _, targetID := range a.TargetIDs_ {
		target, ok := p.Combatants[targetID]
		if !ok {
			return fmt.Errorf("action '%s': target '%s' not found", a.ActionID_, targetID)
		}
		targetNames = append(targetNames, target.Name)
	}

	if len(targetNames) > 0 {
		fmt.Printf("[%s] %s %s targets %v. Message: %s\n", invoker.Name, a.InvokerID_, a.ActionType_, targetNames, a.Message)
	} else {
		fmt.Printf("[%s] %s %s. Message: %s\n", invoker.Name, a.InvokerID_, a.ActionType_, a.Message)
	}

	// Future: Apply damage, apply status effects, etc.
	return nil
}

// Processor manages the overall turn-based combat state.
type Processor struct {
	Combatants         map[string]*Combatant // Map of all combatants by their ID
	TurnOrder          []string              // Ordered IDs of combatants for the current turn
	CurrentCombatantID string                // The ID of the combatant whose turn it currently is
	ActionQueue        []Action              // Queue of pending actions to be resolved
	TurnNumber         int                   // Current turn number
	// Add other global state relevant to combat
}

// NewProcessor initializes and returns a new Processor.
func NewProcessor() *Processor {
	return &Processor{
		Combatants:  make(map[string]*Combatant),
		TurnOrder:   []string{},
		ActionQueue: make([]Action, 0),
		TurnNumber:  0, // Starting turn
	}
}

// AddCombatant adds a combatant to the combat system.
func (p *Processor) AddCombatant(c *Combatant) {
	p.Combatants[c.ID] = c
	// Initial placement in turn order will be handled by a separate initiative sorting logic
}

// RemoveCombatant removes a combatant from the combat system.
func (p *Processor) RemoveCombatant(combatantID string) {
	delete(p.Combatants, combatantID)
	// Also remove from TurnOrder if present (not implemented here yet)
}

// QueueAction adds an action to the end of the action queue.
// Actions in the queue are processed in FIFO order.
func (p *Processor) QueueAction(action Action) {
	p.ActionQueue = append(p.ActionQueue, action)
}

// ResolveNextAction processes the next action in the queue.
// It dequeues the action and calls its Execute method.
// Returns the resolved action and any error encountered during execution.
func (p *Processor) ResolveNextAction() (Action, error) {
	if len(p.ActionQueue) == 0 {
		return nil, fmt.Errorf("action queue is empty")
	}

	action := p.ActionQueue[0]
	p.ActionQueue = p.ActionQueue[1:] // Dequeue the action

	err := action.Execute(p) // Execute the action with the current processor state
	if err != nil {
		return nil, fmt.Errorf("failed to execute action %s (invoker %s): %w", action.ID(), action.InvokerID(), err)
	}

	return action, nil
}
