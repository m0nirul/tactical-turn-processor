package tacticalturnprocessor

import (
	"testing"
)

// TestNewProcessor tests the NewProcessor function with valid and invalid configurations.
func TestNewProcessor(t *testing.T) {
	// Test with valid config
	cfg := Config{MaxTurns: 10}
	p, err := NewProcessor(cfg)
	if err != nil {
		t.Fatalf("NewProcessor returned an error for valid config: %v", err)
	}
	if p == nil {
		t.Fatalf("NewProcessor returned nil for valid config")
	}
	if p.config.MaxTurns != 10 {
		t.Errorf("Expected MaxTurns to be 10, got %d", p.config.MaxTurns)
	}
	if p.CurrentTurn() != 0 {
		t.Errorf("Expected initial CurrentTurn to be 0, got %d", p.CurrentTurn())
	}

	// Test with invalid config (MaxTurns <= 0)
	invalidCfg := Config{MaxTurns: 0}
	_, err = NewProcessor(invalidCfg)
	if err == nil {
		t.Fatalf("NewProcessor did not return an error for invalid MaxTurns")
	}
	if err != nil && err.Error() != "max turns must be positive: invalid turn number" {
		t.Errorf("Expected error 'max turns must be positive', got '%v'", err)
	}
}

// TestAddUnit tests the AddUnit method.
func TestAddUnit(t *testing.T) {
	cfg := Config{MaxTurns: 10}
	p, _ := NewProcessor(cfg)

	unit1 := Unit{ID: "player-1", Initiative: 10, Health: 100}
	err := p.AddUnit(unit1)
	if err != nil {
		t.Fatalf("AddUnit failed: %v", err)
	}

	retrievedUnit, err := p.GetUnit("player-1")
	if err != nil {
		t.Fatalf("GetUnit failed: %v", err)
	}
	if retrievedUnit.ID != unit1.ID {
		t.Errorf("Expected unit ID %s, got %s", unit1.ID, retrievedUnit.ID)
	}

	// Test adding a duplicate unit
	err = p.AddUnit(unit1)
	if err == nil {
		t.Errorf("Expected error when adding duplicate unit, got nil")
	}
	if err != nil && err.Error() != "unit with ID 'player-1' already exists" {
		t.Errorf("Expected error 'unit with ID already exists', got '%v'", err)
	}
}

// TestAdvanceTurn tests the AdvanceTurn method.
func TestAdvanceTurn(t *testing.T) {
	cfg := Config{MaxTurns: 2}
	p, _ := NewProcessor(cfg)

	// Test advancing turn within limits
	err := p.AdvanceTurn()
	if err != nil {
		t.Fatalf("AdvanceTurn failed: %v", err)
	}
	if p.CurrentTurn() != 1 {
		t.Errorf("Expected CurrentTurn to be 1, got %d", p.CurrentTurn())
	}

	err = p.AdvanceTurn()
	if err != nil {
		t.Fatalf("AdvanceTurn failed: %v", err)
	}
	if p.CurrentTurn() != 2 {
		t.Errorf("Expected CurrentTurn to be 2, got %d", p.CurrentTurn())
	}

	// Test advancing turn beyond MaxTurns
	err = p.AdvanceTurn()
	if err == nil {
		t.Errorf("Expected error when advancing beyond MaxTurns, got nil")
	}
	if err != nil && err.Error() != "maximum turns (2) reached, combat concluded" {
		t.Errorf("Expected error 'maximum turns reached', got '%v'", err)
	}
}

// TestBasicAttackAction tests the BasicAttackAction's Execute method.
func TestBasicAttackAction(t *testing.T) {
	cfg := Config{MaxTurns: 10}
	p, _ := NewProcessor(cfg)

	attacker := Unit{ID: "attacker", Health: 100}
	target := Unit{ID: "target", Health: 50}

	p.AddUnit(attacker)
	p.AddUnit(target)

	attack := BasicAttackAction{AttackerID: "attacker", TargetID: "target", Damage: 20}
	err := attack.Execute(p)
	if err != nil {
		t.Fatalf("BasicAttackAction Execute failed: %v", err)
	}

	updatedTarget, _ := p.GetUnit("target")
	if updatedTarget.Health != 30 {
		t.Errorf("Expected target health to be 30, got %d", updatedTarget.Health)
	}

	// Test attack on non-existent target
	invalidAttack := BasicAttackAction{AttackerID: "attacker", TargetID: "non-existent", Damage: 10}
	err = invalidAttack.Execute(p)
	if err == nil {
		t.Errorf("Expected error when attacking non-existent target, got nil")
	}
	if err != nil && err.Error() != "attack target 'non-existent' not found: unit not found" {
		t.Errorf("Expected specific error for non-existent target, got '%v'", err)
	}
}
