# Approval submission lookup

In the synthetic projects, an unnamed request for an inserted Account found the active owner process when its entry formula was TRUE. Removing the process, deactivating it, or changing its formula to FALSE produced `NO_APPLICABLE_PROCESS`. The available Salesforce captures support these outcomes. No observed difference had a matching native row that justified a lookup or routing change. The four reported application tests and their project metadata were unavailable for reproduction.

## Reproduce with Glade

From the repository root, run the following commands. The generator creates an independent Salesforce DX project for each state and writes the source API to both the project and Apex class metadata. The test runner uses REST API 67.0 for both source versions. REST API 62.0 is outside the runner's supported REST versions.

```sh
probe=internal/apextest/testdata/approval_lookup
out=$(mktemp -d)
go build -o "$out/glade" ./cmd/glade
python3 -B "$probe/project.py" "$out/projects"
python3 -B "$probe/observe.py" "$out/glade" "$out/projects"
```

Each test method emits its observation through an intentional `APPROVAL_ROW|` assertion. The collector requires an observation or an explicit unsupported outcome for every generated method. A successful submission includes the selected definition from the stored ProcessInstance and the actor from the workitem. For `@TestSetup`, a separate Account carries the outcome into the test method.

## Observed results

All 62 observations at Apex source 62.0 matched their counterparts at 67.0 on base commit `e15f33b0d4587649bac58b319829bd2ef8fb708f`. **Pending** means both overloads returned `isSuccess() == true`, `getErrors() == null`, and one workitem assigned to the owner. **No applicable process** means the default overload threw `System.DmlException` with row status `NO_APPLICABLE_PROCESS`. The partial overload returned `isSuccess() == false`, null instance status, and one error with the same code and the message “No applicable approval process was found.” **Hosted** means Glade raised `UnsupportedFeature` for hosted approval engine routing in both overloads, so there was no ProcessResult or Salesforce StatusCode.

| Project and request | Glade outcome | Existing native evidence |
| --- | --- | --- |
| Active Account.My_Process, TRUE, unnamed or developer name My_Process | Pending, My_Process | approval_namespace submit_none, submit_plain and approval_identifier developer |
| Active, selector Account_My_Process or Account.My_Process | No applicable process | Missing-name control in approval_identifier. Exact spellings need capture |
| Active, queried 15-character Id string | Pending, My_Process | approval_identifier id15 |
| Active, queried 18-character Id string | No applicable process | approval_identifier id |
| Active, pass queried Id directly | Pending, My_Process, in both overloads | Capture the implicit conversion separately from the string forms |
| FALSE formula, unnamed or named | No applicable process | approval_project_capture missing and approval_skip_routes named_false |
| Inactive, unnamed or named | No applicable process | approval_submission inactive_single_default and inactive_single_false cover the named case |
| Two active Account processes, My_Process FALSE and Second_Process TRUE | Unnamed selects Second_Process, Pending. Naming the first gives No applicable process. Naming the second gives Pending | Existing rows cover individual formulas. Selection between two processes on one object needs capture |
| Account.Name field criteria, one or two active processes, matching and nonmatching values | Hosted | Field comparisons need capture |
| Explicit current owner as submitter, owner as approver | Pending, My_Process. SubmittedById and ActorId both match the owner | approval_submission success covers the implicit submitter |
| Explicit nonowner as submitter, owner-only submission and approval | Hosted | Explicit submitter eligibility needs capture |
| No approval metadata, unnamed | No applicable process | approval_project_capture missing_no_process and approval_submission no_applicable_single_default / no_applicable_single_false |
| Only Contact.My_Process exists, submit Account unnamed | No applicable process | approval_submission no_applicable, with object roles reversed |
| Only Contact.My_Process exists, submit Account naming My_Process | Hosted | Explicit foreign-object selection needs capture |
| Namespaced project, unnamed or bare My_Process | Pending, My_Process | approval_namespace submit_none and submit_plain |
| Namespace-prefixed selector in the namespaced or plain project, or Account_My_Process in the namespaced project | No applicable process | approval_namespace submit_prefixed covers the namespace-qualified call inside the namespace |
| Submit inside @TestSetup, submit a setup-inserted record inside @IsTest, and insert then submit inside @IsTest | Active gives Pending. With no process, setup and its later test method both return a failed result with one NO_APPLICABLE_PROCESS error (partial overload). The ordinary test method also exercises the default overload | approval_project_capture submit covers submission in an ordinary test method. Setup-phase calls need capture |

Salesforce documents explicit selection by developer name or Id and evaluation of applicable processes in order when no name is supplied. The native results distinguish the two Id string lengths. The implementation at the pinned revision is in `internal/vm/approval_process_runtime.go`. The documented hosted boundary covers criteria evaluation and approver routing. [Apex ProcessSubmitRequest reference](https://developer.salesforce.com/docs/platform/apex-ref/references/apex-ref/apex-processsubmitrequest.html) · [Glade approval boundary](../../../../docs/STDLIB_COVERAGE.md)

The referenced Salesforce rows are under [conformance](../conformance) in the API 62 and 67 `istest/org.tsv` files. [approval_verify](../conformance/approval_verify/org.tsv) records the null success error list in `submitOnly`.

## Native captures still needed

Use the generated `62.0/<state>` and `67.0/<state>` projects separately. Deploy each state into a clean scratch org with its matching namespace configuration so that another state's metadata cannot affect selection. Run the methods below and retain the assertion payload for each. A method stem followed by `{Default,Partial}` denotes both generated methods in `ApprovalLookupTest`. Default calls `Approval.process(request)`. Partial calls `Approval.process(request, false)`.

| NEEDS-CAPTURE project | Exact method stems or methods |
| --- | --- |
| active | `prefixed{Default,Partial}`, `fullName{Default,Partial}`, `namespaceInPlainOrg{Default,Partial}`, `directId{Default,Partial}`, `owner{Default,Partial}`, `nonowner{Default,Partial}` |
| inactive | `unnamed{Default,Partial}` |
| two | `secondIsTrue{Default,Partial}`, `firstNamed{Default,Partial}`, `secondNamed{Default,Partial}` |
| field | `matches{Default,Partial}`, `misses{Default,Partial}` |
| fields | `matchesFirst{Default,Partial}`, `matchesSecond{Default,Partial}`, `matchesNeither{Default,Partial}` |
| different | `named{Default,Partial}` |
| namespace | `objectPrefixed{Default,Partial}` in the registered namespace used by approval_namespace |
| active and none | `ApprovalLookupSetupTest.setupResult` and `ApprovalLookupSetupTest.submitSetupRecord` |
