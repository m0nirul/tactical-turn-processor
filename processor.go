package processor

import "sort"

// Combatant defines the interface for any entity that can participate in combat.
// This allows for flexible entity types to be used with the processor.
type Combatant interface {
	GetID() string
	GetName() string
	GetCurrentHP() int
	GetMaxHP() int
	GetInitiative() int
	IsAlive() bool
	TakeDamage(amount int)
}

// Agent is a basic concrete implementation of the Combatant interface.
// It can be used for simple combatants or embedded within more complex game entities.
type Agent struct {
	ID         string
	Name       string
	CurrentHP  int
	MaxHP      int
	Initiative int
}

// NewAgent creates a new basic combat agent.
func NewAgent(id, name string, maxHP, initiative int) *Agent {
	return &Agent{
		ID:         id,
		Name:       name,
		CurrentHP:  maxHP,
		MaxHP:      maxHP,
		Initiative: initiative,
	}
}

// GetID returns the unique identifier of the agent.
func (a *Agent) GetID() string         { return a.ID }
// GetName returns the name of the agent.
func (a *Agent) GetName() string       { return a.Name }
// GetCurrentHP returns the agent's current hit points.
func (a *Agent) GetCurrentHP() int     { return a.CurrentHP }
// GetMaxHP returns the agent's maximum hit points.
func (a *Agent) GetMaxHP() int         { return a.MaxHP }
// GetInitiative returns the agent's initiative value.
func (a *Agent) GetInitiative() int    { return a.Initiative }
// IsAlive checks if the agent's current HP is greater than 0.
func (a *Agent) IsAlive() bool         { return a.CurrentHP > 0 }

// TakeDamage reduces the agent's current HP by the given amount.
// HP will not drop below 0.
func (a *Agent) TakeDamage(amount int) {
	a.CurrentHP -= amount
	if a.CurrentHP < 0 {
		a.CurrentHP = 0
	}
}

// Processor manages the combat state and turn order.
type Processor struct {
	combatants map[string]Combatant // Map of combatant ID to Combatant interface
}

// NewProcessor creates a new combat processor.
func NewProcessor() *Processor {
	return &Processor{
		combatants: make(map[string]Combatant),
	}
}

// AddCombatant adds a combatant to the processor.
// It now accepts any type that implements the Combatant interface.
func (p *Processor) AddCombatant(c Combatant) {
	p.combatants[c.GetID()] = c
}

// GetCombatants returns a slice of all active combatants.
// The returned slice contains Combatant interfaces.
func (p *Processor) GetCombatants() []Combatant {
	var list []Combatant
	for _, c := range p.combatants {
		list = append(list, c)
	}
	return list
}

// GetTurnOrder returns combatants sorted by initiative in descending order.
// Only alive combatants are included in the turn order.
func (p *Processor) GetTurnOrder() []Combatant {
	var activeCombatants []Combatant
	for _, c := range p.combatants {
		if c.IsAlive() {
			activeCombatants = append(activeCombatants, c)
		}
	}

	sort.SliceStable(activeCombatants, func(i, j int) bool {
		// Sort by initiative descending
		return activeCombatants[i].GetInitiative() > activeCombatants[j].GetInitiative()
	})

	return activeCombatants
}
