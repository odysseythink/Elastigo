package recovery

import "testing"

func TestRecoveryPlan(t *testing.T) {
	plan := NewRecoveryPlan("idx", 0, "n1", "n2")
	if plan.State != RecoveryInit {
		t.Error("expected INIT")
	}
	plan.SetState(RecoveryTransferring)
	if plan.State != RecoveryTransferring {
		t.Error("expected TRANSFERRING")
	}
	plan.SetState(RecoveryDone)
	if plan.State != RecoveryDone {
		t.Error("expected DONE")
	}
}
