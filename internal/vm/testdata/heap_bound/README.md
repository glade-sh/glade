# Strict heap bound shapes

Synthetic Apex for `heap_bound_test.go`. Nothing here is a Salesforce capture.
The tests compare Glade with itself: the exact strict heap check against the
running heap bound (`heap_bound.go`), statement by statement.

`project/` holds test classes that write the heap in the ways the bound has to
follow: collections, objects, SObjects, statics, DML, queries, callbacks from
native code, native calls on fields, JSON and XML writers, DOM documents,
`System.runAs`, rollbacks. Two `HeapEdgeTest` methods fail on purpose, with the
bound on or off: `probeFigure` puts the heap figure in its assertion message,
and `stringDouble` grows a String past its length limit. So do all of
`HeapReadingsTest`, which report the sum of one heap reading per pass, of
`HeapWindowTest`, which report what jobs and event subscribers read, and of
`HeapKeptReadingsTest`, which change what a reading may keep a size for and
report every reading. `HeapGrowthShapes` has
the loops `heap_growth_test.go` runs with few and with many passes.

`exec/` holds anonymous programs. Each runs under several heap caps, so a
LimitException lands early, late or not at all. `HeapHolder.unit` scales the
strings they build.
