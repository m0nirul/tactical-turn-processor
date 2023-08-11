package processor_test

import (
	"tactical-turn-processor/processor"
	"testing"
)

func TestNewTurnProcessor(t *testing.T) {
	tp := processor.NewTurnProcessor()
	if tp == nil {
		t.Fatal("NewTurnProcessor returned nil")
	}

	// Verify the processor can accept combatants immediately without panicking
	c := &processor.Combatant{ID: "test1", Name: "Test Combatant", Initiative: 10}
	err := tp.AddCombatant(c)
	if err != nil {
		t.Errorf("AddCombatant failed on first addition after NewTurnProcessor: %v", err)
	}
	
	retrievedC, err := tp.GetCombatant("test1")
	if err != nil {
		t.Errorf("GetCombatant failed after adding combatant: %v", err)
	}
	if retrievedC == nil || retrievedC.ID != c.ID {
		t.Errorf("Retrieved combatant does not match added combatant. Expected ID %s, Got %v", c.ID, retrievedC)
	}
}

func TestAddCombatant(t *testing.T) {
	tp := processor.NewTurnProcessor()
	c1 := &processor.Combatant{ID: "c1", Name: "Warrior", Initiative: 10}
	c2 := &processor.Combatant{ID: "c2", Name: "Mage", Initiative: 12}

	// Add first combatant
	err := tp.AddCombatant(c1)
	if err != nil {
		t.Fatalf("AddCombatant failed for c1: %v", err)
	}

	// Add second combatant
	err = tp.AddCombatant(c2)
	if err != nil {
		t.Fatalf("AddCombatant failed for c2: %v", err)
	}

	// Try to add a duplicate combatant
	err = tp.AddCombatant(c1)
	if err == nil {
		t.Error("AddCombatant did not return error for duplicate combatant")
	}
	expectedErr := "combatant with ID 'c1' already exists"
	if err != nil && err.Error() != expectedErr {
		t.Errorf("Expected error '%s', got '%v'", expectedErr, err)
	}

	// Ensure number of combatants is correct (indirectly)
	if _, err := tp.GetCombatant("c1"); err != nil {
		t.Errorf("Combatant c1 unexpectedly not found after adding duplicate: %v", err)
	}
	if _, err := tp.GetCombatant("c2"); err != nil {
		t.Errorf("Combatant c2 unexpectedly not found after adding duplicate: %v", err)
	}

	// Test adding to a nil-initialized processor (should be handled by defensive check)
	var nilTp processor.TurnProcessor // zero-initialized, combatants map is nil
	c3 := &processor.Combatant{ID: "c3", Name: "Rogue", Initiative: 15}
	err = nilTp.AddCombatant(c3)
	if err != nil {
		t.Errorf("AddCombatant failed for nil-initialized processor: %v", err)
	}
	retrievedC3, err := nilTp.GetCombatant("c3")
	if err != nil || retrievedC3 == nil || retrievedC3.ID != c3.ID {
		t.Errorf("Combatant c3 not found in nil-initialized processor after addition: %v", err)
	}
}

func TestGetCombatant(t *testing.T) {
	tp := processor.NewTurnProcessor()
	c1 := &processor.Combatant{ID: "archer", Name: "Archer", Initiative: 8}
	
	// Add a combatant
	err := tp.AddCombatant(c1)
	if err != nil {
		t.Fatalf("Failed to add combatant for GetCombatant test: %v", err)
	}

	// Get existing combatant
	foundC, err := tp.GetCombatant("archer")
	if err != nil {
		t.Errorf("GetCombatant returned an unexpected error for existing combatant: %v", err)
	}
	if foundC == nil || foundC.ID != "archer" {
		t.Errorf("GetCombatant returned incorrect combatant. Expected ID 'archer', got %v", foundC)
	}

	// Try to get non-existent combatant
	_, err = tp.GetCombatant("nonexistent")
	if err == nil {
		t.Error("GetCombatant did not return an error for a non-existent combatant")
	}
	expectedErr := "combatant with ID 'nonexistent' not found"
	if err != nil && err.Error() != expectedErr {
		t.Errorf("Expected error '%s', got '%v'", expectedErr, err)
	}

	// Test GetCombatant on an empty processor created via NewTurnProcessor
	emptyTp := processor.NewTurnProcessor()
	_, err = emptyTp.GetCombatant("anyid")
	if err == nil {
		t.Error("GetCombatant on empty NewTurnProcessor did not return an error")
	}
	expectedEmptyErr := "combatant with ID 'anyid' not found"
	if err != nil && err.Error() != expectedEmptyErr {
		t.Errorf("Expected error '%s' for empty processor, got '%v'", expectedEmptyErr, err)
	}

	// Test GetCombatant on a nil-initialized processor
	var nilMapTp processor.TurnProcessor // zero-initialized, combatants map is nil
	_, err = nilMapTp.GetCombatant("anyid")
	if err == nil {
		t.Error("GetCombatant on nil-initialized processor did not return an error")
	}
	expectedNilMapErr := "combatant with ID 'anyid' not found (processor internal map not initialized)"
	if err != nil && err.Error() != expectedNilMapErr {
		t.Errorf("Expected error '%s' for nil-initialized processor, got '%v'", expectedNilMapErr, err)
	}
}
