package main

import (
 "context"
 "encoding/json"
 "errors"
 "slices"
 "time"
)

// Immutable key for a single target selection, bound to a document revision.
// The UI must compare this with its current state before asking for approval.
type exportProbeKey struct {
 Generation uint64
 Document string
 Revision uint64
 Source string
 Original string
 Destination string
}

type exportProbeResult struct {
 Key exportProbeKey
 Approval exportTargetApproval
 Err error
}

// Start only after a target has been selected. The caller owns cancellation,
// generation tracking and UI delivery. No GUI calls or writes in this worker.
func startExportTargetProbe(ctx context.Context, key exportProbeKey,
 probe func(context.Context, exportProbeKey) (json.RawMessage, error)) <-chan exportProbeResult {
 result := make(chan exportProbeResult, 1)
 go func() {
  defer close(result)
  ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
  defer cancel()
  r := exportProbeResult{Key:key}
  if err := ctx.Err(); err != nil { r.Err=err } else {
   raw, err := probe(ctx,key)
   if err == nil { err=ctx.Err() }
   if err == nil { r.Approval, err=newExportTargetApproval(raw) }
   r.Err=err
  }
  result<-r
 }()
 return result
}

func (r exportProbeResult) approvalFor(current exportProbeKey) (exportTargetApproval,error) {
 if r.Key!=current {return exportTargetApproval{},errors.New("stale export target probe")}
 if r.Err!=nil {return exportTargetApproval{},r.Err}
 if len(r.Approval.Snapshot)==0 {return exportTargetApproval{},errors.New("missing export target probe")}
 // This is a candidate for confirmation, not permission to overwrite.
 return r.Approval,nil
}

// Page content identity is independent of preview rendering generations.
type exportContentSnapshot[R, B comparable] struct {
 order []int
 rotations []R
 bookmarks []B
}
func (s exportContentSnapshot[R, B]) equal(other exportContentSnapshot[R, B]) bool {
 return slices.Equal(s.order,other.order)&&slices.Equal(s.rotations,other.rotations)&&slices.Equal(s.bookmarks,other.bookmarks)
}
