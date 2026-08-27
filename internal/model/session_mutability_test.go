package model

import "testing"

func TestCanAcceptChangesUsesFinalizedState(t *testing.T) {
	session := ReviewSession{State: SessionFinalized}
	if session.CanAcceptChanges() {
		t.Fatalf("finalized session without an audit timestamp was considered writable: %#v", session)
	}
}
