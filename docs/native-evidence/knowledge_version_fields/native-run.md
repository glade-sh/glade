# Knowledge version fields (G-57-58-06, G-59-60-09)

Salesforce Developer scratch org provisioned with the Knowledge feature
(features `["Knowledge"]` plus `knowledgeSettings.enableKnowledge`, the
`project-scratch-def.json` committed beside the fixture's `org.tsv`),
capture date 2026-11-23 UTC, sf `@salesforce/cli/2.159.7`; the org was
deleted and verified gone after the run (RUN-FACTS.txt in the fixture).
Route: REST describes
(`/services/data/v{57..62}.0/sobjects/{Knowledge__kav,KnowledgeArticleVersion,KnowledgeArticle}/describe`)
and REST SOQL (`sf data query --api-version {57,58}`) on the
Knowledge-enabled org, one org for all rows. The rows live in
`internal/apextest/testdata/conformance/knowledge_version_fields/org.tsv`
and capture REST behavior only; Apex routes are not established by these rows.

Observation: `NextReviewDate` is absent from the `Knowledge__kav` and
`KnowledgeArticleVersion` describes at 57.0 (39 fields) and present at
58.0 (40 fields), and `SELECT NextReviewDate FROM Knowledge__kav` rejects
at 57.0 with `No such column 'NextReviewDate' on entity 'Knowledge__kav'.`
and runs at 58.0 — a real version gate at B=58.0 (census rows
C-object-57-58-125/126, Object Reference pp.2317 and 2331).
`LargeLanguageModel` on both version objects and `IsGeneratedByLlm` on
`KnowledgeArticle` are absent at 57.0/58.0 and present at 59.0 and 60.0 —
a real version gate at B=59.0 (census rows C-object-59-60-183/184, Object
Reference pp.2482 and 2485; the Object Reference prints the pair under the
59->60 addition, and the first native version carrying the fields is
59.0). Membership is constant on each side of both boundaries in the captured REST rows (57.0 through 62.0). Uncaptured versions and Apex routes retain their prior behavior.

The same capture probed the four 61->62 `Knowledge__kav` external fields
(ExternalRef, ExternalSourceId, ExternalUrl, IsExternalData): absent from
describe and SOQL at BOTH 61.0 and 62.0 on this org shape — identical
sides, recorded as not-gated org state in the census (not part of this
fixture).
