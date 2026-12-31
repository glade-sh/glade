package vm

// FlowChargeCounts gives the counts that rows of one delete share for an element
// of their flows. DML rows are not among them: each submitted row counts.
func (vm *VM) FlowChargeCounts() [5]*int {
	now := &vm.limits
	return [5]*int{&now.Queries, &now.AggregateQueries, &now.QueryRows, &now.SOSLQueries, &now.DMLStatements}
}

// FlowAggregateCount points at the aggregate queries that flows counted.
func (vm *VM) FlowAggregateCount() *int { return &vm.limits.flowAggregates }
