package processor

import (
	"reflect"
	"testing"
)

func TestProcessor_AddAndGetCombatants(t *testing.T) {
	p := NewProcessor()

	// Use the concrete Agent type which implements Combatant
	c1 := NewAgent("c1", "Hero", 100, 10)
	c2 := NewAgent("c2", "Goblin", 50, 5)

	p.AddCombatant(c1)
	p.AddCombatant(c2)

	combatants := p.GetCombatants()

	if len(combatants) != 2 {
		t.Errorf("Expected 2 combatants, got %d", len(combatants))
	}

	// Verify combatants are present and accessible via interface methods
	foundC1 := false
	foundC2 := false	
	for _, c := range combatants {
		if c.GetID() == "c1" {
			foundC1 = true
			if c.GetName() != "Hero" {
				t.Errorf("Expected c1 name 'Hero', got '%s'", c.GetName())
			}
			if c.GetMaxHP() != 100 {
				t.Errorf("Expected c1 MaxHP 100, got %d", c.GetMaxHP())
			}
		}
		if c.GetID() == "c2" {
			foundC2 = true
			if c.GetMaxHP() != 50 {
				t.Errorf("Expected c2 MaxHP 50, got %d", c.GetMaxHP())
			}
		}
	}
	if !foundC1 {
		t.Errorf("Combatant c1 not found")
	}
	if !foundC2 {
		t.Errorf("Combatant c2 not found")
	}
}

func TestAgent_TakeDamage(t *testing.T) {
	agent := NewAgent("test", "Dummy", 100, 10)
	
	agent.TakeDamage(30)
	if agent.GetCurrentHP() != 70 {
		t.Errorf("Expected 70 HP, got %d", agent.GetCurrentHP())
	}
	agent.TakeDamage(80) // Overkill
	if agent.GetCurrentHP() != 0 {
		t.Errorf("Expected 0 HP after overkill, got %d", agent.GetCurrentHP())
	}
	if agent.IsAlive() {
		t.Errorf("Expected agent to be not alive, but IsAlive returned true")
	}
}

func TestProcessor_GetTurnOrder(t *testing.T) {
	p := NewProcessor()

	c1 := NewAgent("c1", "Hero", 100, 10)
	c2 := NewAgent("c2", "Goblin", 50, 5)
	c3 := NewAgent("c3", "Orc", 80, 15) // Highest initiative
	c4 := NewAgent("c4", "Dead", 10, 20) // Highest initiative but dead
	c4.TakeDamage(100) // Ensure c4 is dead

	p.AddCombatant(c1)
	p.AddCombatant(c2)
	p.AddCombatant(c3)
	p.AddCombatant(c4)

	turnOrder := p.GetTurnOrder()

	if len(turnOrder) != 3 {
		t.Fatalf("Expected 3 combatants in turn order (excluding dead), got %d", len(turnOrder))
	}

	// Expected order: c3 (15), c1 (10), c2 (5)
	expectedIDs := []string{"c3", "c1", "c2"}
	actualIDs := make([]string, len(turnOrder))
	for i, c := range turnOrder {
		actualIDs[i] = c.GetID()
	}

	if !reflect.DeepEqual(actualIDs, expectedIDs) {
		t.Errorf("Incorrect turn order.\nExpected: %v\nGot: %v", expectedIDs, actualIDs)
	}

	// Test with a combatant dying during combat
	c1.TakeDamage(100) // c1 dies
	turnOrderAfterDeath := p.GetTurnOrder()

	if len(turnOrderAfterDeath) != 2 {
		t.Fatalf("Expected 2 combatants after c1 dies, got %d", len(turnOrderAfterDeath))
	}

	expectedIDsAfterDeath := []string{"c3", "c2"}
	actualIDsAfterDeath := make([]string, len(turnOrderAfterDeath))
	for i, c := range turnOrderAfterDeath {
		actualIDsAfterDeath[i] = c.GetID()
	}

	if !reflect.DeepEqual(actualIDsAfterDeath, expectedIDsAfterDeath) {
		t.Errorf("Incorrect turn order after c1 dies.\nExpected: %v\nGot: %v", expectedIDsAfterDeath, actualIDsAfterDeath)
	}
}
