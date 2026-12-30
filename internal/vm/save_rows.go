package vm

import (
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// A view follows submitted positions, independently of trigger sorting, Id
// allocation and the store. The initial contiguous range needs no slice.
type saveRows struct {
	offset int
	slots  []int
}

func (r saveRows) slot(i int) int {
	if i < len(r.slots) {
		return r.slots[i]
	}
	return r.offset + i
}

func (r saveRows) chunk(start, end int) saveRows {
	if r.slots == nil {
		return saveRows{offset: r.offset + start}
	}
	return saveRows{slots: r.slots[start:end]}
}

type saveFailure struct {
	slot   int
	stage  string
	detail storage.ID
	parent storage.ID
	field  string
	errors []dml.Error
}

// Preserve a failure before narrowing the view. One input can have several
// causes, including both links of a move.
func (r saveRows) survivors(results []dml.Result, stage string, failures *[]saveFailure) saveRows {
	var slots []int
	for i, row := range results {
		if !row.Success && row.Error != "" {
			if slots == nil {
				slots = make([]int, 0, len(results)-1)
				for j := 0; j < i; j++ {
					slots = append(slots, r.slot(j))
				}
			}
			if failures != nil {
				*failures = append(*failures, saveFailure{slot: r.slot(i), stage: stage, detail: row.ID, errors: dmlResultErrors(row)})
			}
		} else if slots != nil {
			slots = append(slots, r.slot(i))
		}
	}
	if slots == nil {
		return r
	}
	return saveRows{slots: slots}
}

// Before-save interviews can run before Id allocation. Use the same source
// positions as partial saves, scoped to one attempt, until the Ids are known.
type flowOmissions map[int]string

func (m *flowOmissions) note(slot int, part string) {
	if part == "" {
		return
	}
	if *m == nil {
		*m = make(flowOmissions)
	}
	(*m)[slot] = part
}

func (m flowOmissions) resume(engine *dml.Engine, results []dml.Result, rows saveRows) {
	if len(m) == 0 {
		return
	}
	for i, r := range results {
		if r.Success {
			engine.ContinueFlowSave(r.ID, m[rows.slot(i)])
		}
	}
}
