package recovery

import "time"

type RecoveryState string

const (
	RecoveryInit         RecoveryState = "INIT"
	RecoveryTransferring RecoveryState = "TRANSFERRING"
	RecoveryVerifying    RecoveryState = "VERIFYING"
	RecoveryDone         RecoveryState = "DONE"
	RecoveryFailed       RecoveryState = "FAILED"
)

type RecoveryPlan struct {
	Index      string
	ShardID    int
	SourceNode string
	TargetNode string
	State      RecoveryState
	StartTime  time.Time
	DocsTotal  int64
	DocsDone   int64
}

func NewRecoveryPlan(index string, shardID int, sourceNode, targetNode string) *RecoveryPlan {
	return &RecoveryPlan{
		Index:      index,
		ShardID:    shardID,
		SourceNode: sourceNode,
		TargetNode: targetNode,
		State:      RecoveryInit,
		StartTime:  time.Now(),
	}
}

func (p *RecoveryPlan) SetState(state RecoveryState) { p.State = state }
