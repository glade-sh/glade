# DML policies in a plain Developer scratch org

Each row in [org.tsv](../../../internal/apextest/testdata/conformance/dml_policies/plain_developer/org.tsv) records the payload of a Salesforce named Apex test's intentional assertion. The receipt column locates the per-method, per-source-API result under `grid-retriage-int6/` at Git revision `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`. The manifest column uses the same prefix at `ec74ff52b506ef730467ab8803cca475ec786462`. Each method has an individual receipt at each API from 50.0 through 68.0.

The manifests specify the default Developer scratch definition. Stage the six classes, two triggers and queue from the linked project, preserving their names. Their source blobs and both trigger sidecars match the archived manifests. Set the project's source API and each Apex class and trigger sidecar to the row API. The manifests omit the custom duplicate, matching and assignment rules. Run the selected named test and compare the entire assertion payload. [Fixture project](../../../internal/apextest/testdata/conformance/dml_policies/project)

For a CLI replay, write `{"edition":"Developer","orgName":"DML policies"}` to `config/project-scratch-def.json` in the staged project. Leave `duplicateRules.standard` unset so the run exercises the scratch definition's default. From the repository root, set `project` to the staged directory and `api` to its source version (for example, `50.0`). Select the 23 methods captured at that API.

```sh
fixture=internal/apextest/testdata/conformance/dml_policies
methods=$(awk -F '\t' -v api="$api" '$1 == api {print $2}' "$fixture/plain_developer/org.tsv" | paste -sd, -)
glade test --project "$project" --filter "$methods" --no-serve --no-cache --parallelism 1 --json
```

The observation assertions produce exit code 100. Match each captured method to its row in the JSON `tests` array and compare the complete `problem.message`, including the `Assertion Failed: OBSERVED|` prefix, method name and payload.

The original project's custom rules have separate native captures under the fixture’s `native/` and `routes/native/` directories. With those rules deployed, the matching Case transfers to the queue and its update triggers observe the new owner. In the plain Developer org the Case stays with its original owner and the requested default rule adds no update pass. Standard Contact duplicate rules reject the second matching insert and the insert path of database upsert. The partial list insert saves the distinct contact and rejects the matching contact.

Glade at `481bd978734143cf23a5b74ae4d25d65e2d151eb` differed on all 342 reported pairs when replayed with the archived manifest. A separate replay with the standard duplicate rules explicitly enabled reproduced the native duplicate outcomes. The Case methods still recorded an extra update pass. With the scratch defaults and Case assignment fixes applied, all 342 pairs and all 95 additional control pairs matched their native receipts.

A separate scratch-org capture verified the active rules directly and retained both configurations. Its standard-rule column agrees with the archive for all 342 reported pairs and the 19 shared control pairs. [Independent native capture](../../native-evidence/dml_policy_rule_configurations/native-run.md)
