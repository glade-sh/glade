# Flow: null record assignment to a Get Records output

Applies to autolaunched flows started from Apex at API 50.0 through 68.0.

## Native behavior

A flow runs Get Records with automatic first-record storage, then an
Assignment sets that Get Records element to a record variable that is null.
Native completes the interview. A subflow that receives the element as a
record input sees null. A later run of the same Get Records element stores
its result again.

Evidence, under `internal/apextest/testdata/conformance/`:

- `flow_subflow_scalar_precedence/org.tsv`: the Lookup routes at 62.0 and
  67.0, anonymous and `@IsTest`.
- `flow_lookup_null_assignment/class_api/org.tsv`: class API 50.0, 54.0,
  58.0, 61.0, 64.0, 66.0 and 68.0 with the flow at 62.0.
- `flow_lookup_null_assignment/axes/org.tsv`: class API 50.0 through 68.0,
  flow API 50.0, 54.0, 58.0, 61.0, 64.0, 66.0 and 68.0, explicit null and
  omitted input, a Get Records with no match, `Invocable.Action`, with,
  without and inherited sharing, `System.runAs`, `@future`, a trigger with
  1, 2 and 3 rows, and a loop that reruns the Get Records element.

## Model

The rule applies when all of these hold:

1. The interview was started from Apex (`Flow.Interview` or
   `Invocable.Action`) and the assignment runs in that interview's own frame.
2. The interview has no triggering record.
3. The assignment has no literal, formula or action-output value.
4. Its target is the bare name of a Get Records element with automatic
   first-record storage.
5. Its source is the bare name of a declared, non-collection record variable
   of the same object.
6. That variable is null: passed as null, or never set.
7. The target name does not resolve as a field.

Then the element's stored record is cleared and reads as null. A later run
of the same Get Records element stores its result again.

`Invocable.Action` admits a flow with such an assignment only when its
top-level steps are Get Records, Subflow, these assignments, and the captured
steps around them:

- a Decision with one rule, "the element Is Null true", whose outcomes each
  assign a literal to a text variable. Before the clear it is the last step
  and both outcomes lead to the clear. After the clear the rule may test one
  field of the element instead;
- an Assignment that copies one field of the element to a text variable,
  before or after the clear;
- after the clear, an Assignment of a literal to a text variable, or a copy
  of the cleared element to a record variable of its object.

The rest of the flow must pass the general action check, no element may write
the source variable, and the invocation must supply no non-null value
for it. `flow_lookup_null_assignment/routes/org.tsv` (`decide/invomit`,
`readfield/invomit`) and `neighbours/org.tsv` (`decide/invnull`,
`readfield/invnull`) show a decision on the cleared element and a read of one
of its fields after the clear, with the input omitted or passed as null.

## Steps around the clear

`flow_lookup_null_assignment/steps/org.tsv` runs five flows at each flow API
50.0 through 68.0, `@IsTest` at class API 50.0 through 68.0, through
`createInterview`, `Flow.Interview.<Name>` and `Invocable.Action`, with the
input passed as null and omitted. Every route completes:

- `qycopy`: a record variable assigned from the cleared element reads null.
  Glade used to copy an empty record.
- `qylit`: a literal assignment after the clear runs.
- `qydecname`: a decision on a field of the cleared element takes its null
  outcome.
- `qybefdec`: a decision on the element before the clear takes its default
  outcome.
- `qybefread`: a field read before the clear returns the field.
- `qytext`, `qytextanon`: the last three at flow API 62.0, `@IsTest` and
  anonymous, reporting any error text. None fails.

Through `Invocable.Action` Glade used to refuse all five.

## Null record variable assigned to a record variable

A flow assigns a record variable that is null to another record variable of
the same object. Native completes the interview and the target reads null,
whether or not an earlier assignment had copied a record into it. Evidence,
`@IsTest` at class API 50.0 through 68.0 with the flow at 62.0:

- `flow_lookup_null_assignment/routes/org.tsv`: `outrec/dynnull`,
  `outrec/invnull` and `outrec/invomit`. The target first holds a copy of a
  Get Records element; Apex reads it as an output variable.
- `flow_lookup_null_assignment/neighbours/org.tsv`: `outrec/dynomit`, a
  target never assigned before (`fresh/*`) and a non-input source that was
  never set (`local/*`), through both `Flow.Interview` and `Invocable.Action`.
- `flow_subflow_scalar_precedence` `*/invocable/Record` rows at 62.0 and
  67.0, and `flow_lookup_null_assignment/class_api/org.tsv`: a subflow that
  receives the variable sees null.
- `flow_lookup_null_assignment/shapes/org.tsv`, anonymous and `@IsTest`:
  the flow at each API 50.0 through 68.0 (`outv/<v>/*`), an input target the
  caller passed (`intgt/*`), a source assigned from another null variable
  (`chain/*`), a source that is a Get Records output with no match
  (`none/dyn`), `Flow.Interview.<Name>` (`typed/*`), an Apex trigger
  (`trigger/*`) and an action call with two invocations (`bulk/nullrecord`).

The rule applies when all of these hold:

1. Apex started the interview (`Flow.Interview` or the Apex
   `Invocable.Action` call) and the assignment runs in its own frame.
2. The assignment operator is Assign, with no literal, formula or merge.
3. The target is a declared, non-collection record variable.
4. The source is the bare name of a declared, non-collection record variable
   of the same object.
5. The source is null: passed as null, omitted, or never set.

Then the target holds null and drops any record copied into it before.
Before this change `Flow.Interview` returned the earlier record when Apex
read the target as an output, and `Invocable.Action` returned the earlier
record for an explicit null and failed for an omitted input.

## Not modeled

These keep their earlier behavior, pinned by
`TestFlowLookupOutputAssignmentPinsMergeBase`,
`TestFlowNullRecordVariableAssignmentPinsMergeBase` and
`TestInvocableFlowLookupNullAssignmentAdmission`:

- A non-null source, a collection or non-record source, a source of another
  object, or a dotted source or target.
- The assignment inside a subflow, or in a record-triggered flow.
- The REST flow action route.
- For a record variable target, the EqualTo operator. For a Get Records
  target, the loaded flow keeps no operator, so every operator takes the
  rule.
- `Invocable.Action` flows with other top-level step kinds, such as a loop or
  Update Records, or with the clear inside a decision.
- Reading a field of a record variable after the null assignment.
- `none/inv`: native returns null. Glade's general `Invocable.Action` check
  refuses a Get Records that stores into a record variable, so the action
  fails before the flow runs. The conformance test skips this one cell.
- Other Decision or Assignment forms around the clear through
  `Invocable.Action`.

## Query limit in the shapes capture

`flow_lookup_null_assignment/shapes/org.tsv` runs 113 interviews in one
transaction. The last eleven cells (`decname/dynomit`, `decname/inv*`,
`beforedec/*`, `beforeread/*`) ran after the 100th Get Records query and show
`EX:System.FlowException` or `failed`. That is the query limit. The `steps`
capture runs the same flows within the limit and they complete. The shapes
test does not compare those eleven cells. Glade does not reach the limit in
that probe; that difference is outside this change.
