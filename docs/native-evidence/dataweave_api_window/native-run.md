# DataWeave caller and resource API versions

A Salesforce Developer scratch org ran this probe on November 29, 2026. The
owned scripts use the same CSV-to-Contact mapping and JSON numeric transform
as the [local project](../../../testdata/local-tests/dataweave-typed).
Caller and resource metadata varied independently over 50.0, 62.0, 63.0 and
68.0. Both generated and dynamic script construction succeeded. The
observations include the exact typed string form, null e-mail, both result
accessors and the exception class for malformed JSON. Changing the source
order of the Contact fields changed the string accessor to the same order at
APIs 50.0 and 68.0. The temporary components
were removed after capture.

On December 8, 2026, a Developer scratch org ran saved Apex probes for the
other caller versions, each paired with the next uncovered resource version
and wrapping from 67.0 to 51.0. This used the different-version pairs in
`TestRunDataWeaveTypedCsvVersionMatrix`. Both entry points, both result
accessors, the malformed JSON control, and the reordered Contact writer
matched the original observations.

On December 8, 2026, two independently deployed replays on one fresh Developer
scratch org matched the saved Apex caller and DataWeave resource API versions at
each version from 50.0 through 68.0. Execute Anonymous used the same API as the
saved caller. Deployments used Metadata API 68.0 in batches to stay within the
org's DataWeave resource limit.

Each replay captured eight observations per version. It ran the typed CSV case
through both constructors, compared the typed fields and string form, used both
accessors on the numeric result, recorded the malformed JSON exception class,
and ran the reversed Contact field order through both constructors. The
replays agreed across all 19 versions. The [capture](org.tsv) preserves the
earlier rows and appends the first replay on lines 226–377 and the second on
lines 378–529. The Dev Hub confirmed deletion of the scratch org after both
replays.

Additional owned controls on API 62.0 and 67.0 established these boundaries.

- A built-in `dw::core::Strings` import resolved. Both `%dw 2.0` and `%dw 2.9`
  headers ran this control at both resource versions.
- A same-project top-level DataWeave module import resolved. An unresolved
  `modules::GladeLocalMissing` reference failed at deployment on APIs 58.0 and
  68.0. Glade resolves modules when executing a script.
- Loading an environment function without evaluating it succeeded. Evaluating
  that function raised `System.DataWeaveScriptException` during execution and
  reported that the Environment privilege was unavailable. The probe used an
  owned variable name with no value.

Salesforce rejected the `text/event-stream` reader in this org for script APIs
62.0, 63.0 and 68.0 with every tested caller. These probes did not distinguish
embedding language levels. They establish the listed transformations and
boundaries for the pinned engine's local contract.

The [namespace probe](namespace.tsv) used an owned API 68.0 managed beta
installed into the unnamespaced scratch org. An Apex class inside the
provider invoked its private script through both paths. Anonymous Apex
outside the provider could use either path for the global script. It received
`System.NoDataFoundException` for dynamic lookup of the private script and
a compile error when constructing the private generated class. The probe
ran at caller APIs 50.0 and 68.0. The synthetic namespace in the fixture
stands in for the provider. The package was uninstalled, then the temporary
beta version and package were deleted.

## Script handle display

An owned API 68.0 script resource was loaded by execute-anonymous callers
at every API from 50.0 through 68.0. For both `Script.createScript` and the
generated resource constructor, `toString()` and `String.valueOf()` returned
the resource name. The probe removed its script metadata after the capture.
`TestRunDataWeaveScriptHandleDisplaysResourceName` replays the 76 observations
as Apex assertions across the same source versions.
