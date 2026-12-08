# Set mutation during iteration

Native test outcomes at APIs 50–68 are retained in `internal/apextest/testdata/conformance/set-mutation-iteration/org.tsv`, with the checked-in sources and `RUN-FACTS.txt`. The capture used intentionally failing test assertions to expose values; cleanup of the original scratch org was verified. The original observations came from version-oracle capture commit `fd22a5bb0764c4c57dd9dd3c4a7f80a080e04ad4`.

Follow-ups recorded ordinary helpers called from saved tests and anonymous Apex at APIs 50–61 and a trigger route, as described in the retained run facts and rows. Those scratch orgs were deleted. The original saved-test observation alone does not establish the behavior of other collection types or mutation shapes.
