# Single email template validation

The capture used a fresh Developer Edition scratch org with the checked-in
scratch definition, default settings, no optional features and no packages.
The deployment included the two owned Apex classes and one available Classic
text template in the public unfiled folder. Each test used isolated data
(`SeeAllData=false`). Send controls used a reserved test-domain address.
The valid template send supplied an owned Contact as the merge target.

On 2026-11-30 UTC, the named test started at 14:54:28 for API 62.0,
14:54:55 for API 67.0 and 14:55:01 for API 68.0. At each API, the capture
set both Apex class metadata versions and the project source version before
deployment. The CLI requests also selected that API. From the fixture project:

```sh
sf project deploy start --source-dir force-app --target-org "$SCRATCH" --api-version "$API" --wait 10
sf apex run test --class-names TemplateMailProbe --synchronous --target-org "$SCRATCH" --api-version "$API" --json
sf apex run --file ../anonymous.apex --target-org "$SCRATCH" --api-version "$API" --json
```

Eight test methods ran at each API. Each reports its observation through an
intentional final assertion carrying `OBS|` (CLI exit 100). The anonymous
invocation reports one debug row (exit 0). The table keeps the payload after
the marker. The scratch org was deleted and its absence from the active
scratch-org list verified.

`TemplateMailProbe` explicitly constructs the source-backed
`TemplateMailRequest`. Guarded tests enter `configure`, which checks both
inputs before calling `apply`. Direct tests call `apply` themselves.
The guard column in the payload stays null when the named test bypasses it.
The anonymous route evaluates the predicate independently.

The native guard rejected both combinations of a body and a template. The
direct setter accepted an owned deployed template alongside a body and threw
`System.StringException` on the malformed string. Body-only and owned
template-only requests reached a successful test send.

The conversion control starts with the deployed template's 15-character Id.
For each subsequent malformed input it reports the exception type, whether
the full exception message matched the input, and whether the prior template
survived. It then clears the template with null. This keeps record IDs out
of the capture.

On Glade commit `e15f33b0d4587649bac58b319829bd2ef8fb708f`, the owned
guard raised its exception. Bypassing it let the getter return `bad`. With
the guard enabled and no body, the first failure was
`INVALID_CROSS_REFERENCE_KEY` in the send result. These
rows identify the first failing operation in the owned source. Identifying
the wrapper selected by an external project requires that test's source
resolution and method-entry trace.

[Native observations and probe source](../../../internal/apextest/testdata/conformance/template_mail_request/)
