package dml

import "github.com/glade-sh/glade/internal/storage"

// A standalone observer need not provide an undo callback. Buffer changes
// until the transaction commits, respecting nested row checkpoints in the meantime.
func (e *Engine) bufferChanges() func(bool) {
	observe, checkpoint := e.ChangeObserver, e.ChangeCheckpoint
	if observe == nil {
		return func(bool) {}
	}
	type change struct {
		op            string
		before, after storage.Record
	}
	var changes []change
	e.ChangeObserver = func(op string, before, after storage.Record) {
		changes = append(changes, change{op, before.Clone(), after.Clone()})
	}
	e.ChangeCheckpoint = func() func() {
		mark := len(changes)
		var restore func()
		if checkpoint != nil {
			restore = checkpoint()
		}
		return func() {
			changes = changes[:mark]
			if restore != nil {
				restore()
			}
		}
	}
	return func(commit bool) {
		e.ChangeObserver, e.ChangeCheckpoint = observe, checkpoint
		if commit {
			for _, change := range changes {
				observe(change.op, change.before, change.after)
			}
		}
	}
}
