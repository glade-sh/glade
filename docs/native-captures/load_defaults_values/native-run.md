Native rows: `internal/apextest/testdata/conformance/load_defaults_values/org.tsv`

Relative paths in this record refer to `internal/apextest/testdata/conformance/load_defaults_values/` unless stated otherwise.

Captured 2026-11-09 in a fresh 30-day plain Developer scratch org from a campaign Dev Hub. The synthetic classes in project/ were deployed at Metadata API 67.0; class metadata pins source APIs 62.0 and 67.0.
Six deliberately failing test methods report values and populated-map membership for newSObject(null,true) and the false control, under an administrator with and without the marketing-user flag and a standard user. org.tsv records the emitted results.
The scratch org was deleted; its ScratchOrgInfo status was verified as Deleted on the Dev Hub.

On 2026-12-09, the three saved methods ran twice at each source API from 50.0 through 68.0 on one fresh Developer scratch org. Tooling confirmed all 19 source versions. Runs 1 and 2 in `org.tsv` preserve each observation, including the API 50.0 and 51.0 exceptions. The Dev Hub confirmed deletion. See `RUN-FACTS.txt` for the controls.
