package processor

import (
	"fmt"
	"testing"
)

// TestProcessor_AddRemoveCombatant tests the basic combatant management functions.
// (Assuming this test was part of previous commits, ensuring foundational methods work)
func TestProcessor_AddRemoveCombatant(t *testing.T) {
	p := NewProcessor()
	c1 := &Combatant{ID: "c1", Name: "Hero", Initiative: 10}
	c2 := &Combatant{ID: "c2", Name: "Goblin", Initiative: 5}

	p.AddCombatant(c1)
	p.AddCombatant(c2)

	if len(p.Combatants) != 2 {
		t.Errorf("Expected 2 combatants, got %d", len(p.Combatants))
	}
	if p.Combatants["c1"] != c1 {
		t.Errorf("Combatant c1 not added correctly")
	}

	p.RemoveCombatant("c1")
	if len(p.Combatants) != 1 {
		t.Errorf("Expected 1 combatant after removal, got %d", len(p.Combatants))
	}
	if _, ok := p.Combatants["c1"]; ok {
		t.Errorf("Combatant c1 was not removed")
	}
}

// TestProcessor_QueueAction verifies that actions are correctly added to the queue.
func TestProcessor_QueueAction(t *testing.T) {
	p := NewProcessor()
	// Add some combatants for action execution context
	p.AddCombatant(&Combatant{ID: "hero1", Name: "Hero", Initiative: 10})
	p.AddCombatant(&Combatant{ID: "goblin1", Name: "Goblin", Initiative: 5})

	action1 := &BasicAction{ActionID_: "act1", InvokerID_: "hero1", ActionType_: "Attack", TargetIDs_: []string{"goblin1"}, Message: "Hero attacks Goblin!"}
	action2 := &BasicAction{ActionID_: "act2", InvokerID_: "goblin1", ActionType_: "Defend", Message: "Goblin defends."}

	p.QueueAction(action1)
	p.QueueAction(action2)

	if len(p.ActionQueue) != 2 {
		t.Errorf("Expected action queue length 2, got %d", len(p.ActionQueue))
	}
	if p.ActionQueue[0].ID() != action1.ID() {
		t.Errorf("Expected first action ID to be '%s', got '%s'", action1.ID(), p.ActionQueue[0].ID())
	}
	if p.ActionQueue[1].ID() != action2.ID() {
		t.Errorf("Expected second action ID to be '%s', got '%s'", action2.ID(), p.ActionQueue[1].ID())
	}
}

// TestProcessor_ResolveNextAction verifies action dequeuing and execution, including error cases.
func TestProcessor_ResolveNextAction(t *testing.T) {
	p := NewProcessor()
	c1 := &Combatant{ID: "c1", Name: "Hero", Initiative: 10}
	c2 := &Combatant{ID: "c2", Name: "Goblin", Initiative: 5}
	p.AddCombatant(c1)
	p.AddCombatant(c2)

	action1 := &BasicAction{ActionID_: "act1", InvokerID_: "c1", ActionType_: "Attack", TargetIDs_: []string{"c2"}, Message: "Hero slashes Goblin."}
	action2 := &BasicAction{ActionID_: "act2", InvokerID_: "c2", ActionType_: "Heal", TargetIDs_: []string{"c2"}, Message: "Goblin heals self."}

	p.QueueAction(action1)
	p.QueueAction(action2)

	// Resolve the first action
	resolvedAction, err := p.ResolveNextAction()
	if err != nil {
		t.Fatalf("ResolveNextAction failed for action1: %v", err)
	}

	if len(p.ActionQueue) != 1 {
		t.Errorf("Expected action queue length 1 after resolving one action, got %d", len(p.ActionQueue))
	}
	if resolvedAction.ID() != action1.ID() {
		t.Errorf("Expected resolved action ID to be '%s', got '%s'", action1.ID(), resolvedAction.ID())
	}

	// Resolve the second action
	resolvedAction, err = p.ResolveNextAction()
	if err != nil {
		t.Fatalf("ResolveNextAction failed for action2: %v", err)
	}

	if len(p.ActionQueue) != 0 {
		t.Errorf("Expected action queue length 0 after resolving all actions, got %d", len(p.ActionQueue))
	}
	if resolvedAction.ID() != action2.ID() {
		t.Errorf("Expected resolved action ID to be '%s', got '%s'", action2.ID(), resolvedAction.ID())
	}

	// Test resolving from an empty queue
	_, err = p.ResolveNextAction()
	if err == nil {
		t.Error("Expected error when resolving from empty queue, got nil")
	}
	if err != nil && err.Error() != "action queue is empty" {
		t.Errorf("Expected 'action queue is empty' error, got: %v", err)
	}

	// Test action with non-existent invoker
	p.QueueAction(&BasicAction{ActionID_: "badAct", InvokerID_: "nonExistent", ActionType_: "Error"})
	_, err = p.ResolveNextAction()
	if err == nil {
		t.Error("Expected error for action with non-existent invoker, got nil")
	}
	if err != nil && fmt.Sprintf("%v", err) != "failed to execute action badAct (invoker nonExistent): action 'badAct': invoker 'nonExistent' not found" {
		t.Errorf("Expected error about non-existent invoker, got: %v", err)
	}

	// Test action with non-existent target
	p.QueueAction(&BasicAction{ActionID_: "badTargetAct", InvokerID_: "c1", ActionType_: "Error", TargetIDs_: []string{"nonExistentTarget"}})
	_, err = p.ResolveNextAction()
	if err == nil {
		t.Error("Expected error for action with non-existent target, got nil")
	}
	if err != nil && fmt.Sprintf("%v", err) != "failed to execute action badTargetAct (invoker c1): action 'badTargetAct': target 'nonExistentTarget' not found" {
		t.Errorf("Expected error about non-existent target, got: %v", err)
	}
}
