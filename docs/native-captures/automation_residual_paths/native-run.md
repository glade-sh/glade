# Named Apex tests across source API versions

On 2026-12-02 UTC, one fresh Developer Edition scratch org ran the owned
automation fixture at every Apex source API from 50.0 through 68.0. The
fixture's object and field definitions, queue, Lead assignment rules,
ResidualFields permission set, ParcelThrow and ParcelCallout Flows, and their
two invocable classes were deployed. The Flows and invocable classes stayed
at 62.0. Copies of ResidualProbe, ResidualRun and ResidualCriteria shared the
version under test, with distinct class names so all versions could coexist.
The test methods used the fixture bodies, including the successful noAction
control. The capture retained the complete JSON string following each
method's OBSERVED assertion marker.

Before assigning ResidualFields, synchronous named tests ran at each matching
API transport version. The istest-no-grant rows record the criteria method.
After assigning ResidualFields to the same user, the asynchronous class test
runner executed all 19 versions using the default CLI transport and the same
assignment rules. The istest rows record its 133 observations. The assigned
synchronous criteria controls at 67.0 and 68.0 also matched the corresponding
asynchronous payloads. The scratch org was deleted and its absence verified
against the creating hub's active scratch orgs.

At APIs 50.0 through 66.0, all 103 criteria inputs returned routing results.
At 67.0 and 68.0, 29 unassigned custom-field inputs returned field-access
errors, including explicitly assigned nulls. All 74 standard-field controls
returned routing results. Assigning ResidualFields restored all 103 routing
results. The original grid omitted the assignment rules, so successful saves
there kept their owner. Its 29 errors occurred on exactly the same inputs.

The asynchronous runner reported UNKNOWN_EXCEPTION at 50.0 and APEX_FAILED
from 51.0 through 68.0. Both retained CANNOT_EXECUTE_FLOW_TRIGGER in the
message detail. Additional API 50.0 and 51.0 test classes each called both
versions of the DML helper. Both exception messages and partial-save errors
followed the helper's API. The CLI synchronous endpoint gave a different
result when invoked at transport API 50.0. It returned CANNOT_EXECUTE_FLOW_TRIGGER
as the outer code and omitted the repeated inner code. The original grid
used the asynchronous runner for these named tests.
