# Case assignment on update

A fresh Developer scratch org had one active Case assignment rule,
`AssignmentProbeRule`. Its only entry assigned the Case to
`AssignmentProbeQueue` when `Case.Subject` equaled `Rule match`. SOQL on
`AssignmentRule` and `QueueSobject` confirmed the active rule and the queue's
Case membership. The project contains the deployed metadata.

Each call to `CaseAssignmentProbe.observe` inserted a fresh Case with subject
`Assignment probe`, origin `Web` and status `New` using keyword DML. The probe
queried the starting owner. For the header and miss rows it attached
`assignmentRuleHeader.useDefaultRule = true` to that same Case before changing
the subject. The control changed the subject to the same matching value as
the header row. The miss used a different subject with the header enabled.
All three used scalar keyword update and queried the saved Case.

## Native execution

The project source version, class metadata versions, deployment API and
invocation API were set to the version in each row. For each version, the
anonymous Apex invocation called the deployed class once per line of
`cases.tsv`, in order, in a single transaction. Its debug statements were:

```apex
System.debug('PROBE|header|' + CaseAssignmentProbe.observe(true, 'Rule match'));
System.debug('PROBE|control|' + CaseAssignmentProbe.observe(false, 'Rule match'));
System.debug('PROBE|miss|' + CaseAssignmentProbe.observe(true, 'Rule miss'));
```

The first four result columns in `org.tsv` are the debug booleans, with log
delimiters decoded. They compare the initial owner to the running user,
the saved subject to the requested value, and the final owner to the
configured queue and the running user. The last column records the native
test result for the corresponding method in `CaseAssignmentProbeTest`.
Each test method ran in its own test transaction and asserted all four values.

| API | Named class via anonymous Apex (UTC) | Named Apex tests (UTC) |
| --- | --- | --- |
| 62.0 | 2026-11-30 11:38:09 | 2026-11-30 11:39:16 |
| 67.0 | 2026-11-30 11:38:17 | 2026-11-30 11:39:21 |
| 68.0 | 2026-11-30 11:38:23 | 2026-11-30 11:39:26 |

From the versioned project, the capture used `sf project deploy start
--source-dir force-app`, `sf apex run --file capture.apex` with the statements
above, and `sf apex run test --tests CaseAssignmentProbeTest --synchronous`.
Each command used the scratch org and the indicated API. After the last run,
the scratch org was deleted and its removal verified in the Dev Hub.

## Pinned Glade comparison

At `e15f33b0d4587649bac58b319829bd2ef8fb708f`, `glade exec --project .`
executed the same three statements against the same project metadata at all
three APIs. Its nine rows matched Salesforce. A matching update with the
default rule header transferred ownership to the queue. The no-header control
and the nonmatching update retained the running user.
