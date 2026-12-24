---
description: What differs from Salesforce in Apex, automation, local data, permissions, LWC and Visualforce, and which API versions count.
pageType: compatibility
canonicalTask: /guide/known-limitations
---

# Known limits

What to check in Salesforce. [What works](/what-works) has the short list of what runs.

## Highest-impact limits

<table class="glade-limits-table" role="table" aria-labelledby="highest-impact-limits">
  <thead role="rowgroup">
    <tr role="row">
      <th scope="col" role="columnheader">Limit</th>
      <th scope="col" role="columnheader">Impact</th>
      <th scope="col" role="columnheader">How to check</th>
      <th scope="col" role="columnheader">Workaround</th>
    </tr>
  </thead>
  <tbody role="rowgroup">
    <tr role="row">
      <th scope="row" role="rowheader">CPU time is estimated from work performed</th>
      <td role="cell"><span aria-hidden="true" class="limit-label">Impact</span>A test near a governor limit can pass locally and fail in an org.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">How to check</span>Run the limit-sensitive test in Salesforce and compare governor use.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">Workaround</span>Keep an org run for those tests.</td>
    </tr>
    <tr role="row">
      <th scope="row" role="rowheader">Without profile metadata, custom-object permissions are more permissive than a Standard User's</th>
      <td role="cell"><span aria-hidden="true" class="limit-label">Impact</span>A test that expects a permission error can pass locally when it should fail, or the reverse.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">How to check</span>Run the test as the same user and profile in Salesforce.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">Workaround</span>Set explicit <a href="/reference/config#org-features-and-test-permissions">test-user permissions</a> and <code>test.permissionSets</code>.</td>
    </tr>
    <tr role="row">
      <th scope="row" role="rowheader">Local Flow omits screen and wait nodes, after-delete flows, and hosted scheduling</th>
      <td role="cell"><span aria-hidden="true" class="limit-label">Impact</span>A Flow path that depends on those nodes does not run locally.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">How to check</span>Check the Flow's nodes against this list, then run the path in Salesforce.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">Workaround</span>None locally. Keep that path as an org test.</td>
    </tr>
    <tr role="row">
      <th scope="row" role="rowheader">Live OAuth, deployment, retrieval, and email, notification and event delivery need Salesforce</th>
      <td role="cell"><span aria-hidden="true" class="limit-label">Impact</span>Local runs cannot show that these work.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">How to check</span>Test them in an org.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">Workaround</span>Mock callouts and side effects in local tests.</td>
    </tr>
    <tr role="row">
      <th scope="row" role="rowheader">Null ordering and index order follow captured cases only</th>
      <td role="cell"><span aria-hidden="true" class="limit-label">Impact</span>Unordered or <code>NULLS FIRST</code>/<code>NULLS LAST</code> queries can return a different order than Salesforce.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">How to check</span>Compare the result order in Salesforce.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">Workaround</span>Add <code>ORDER BY</code> when order matters.</td>
    </tr>
    <tr role="row">
      <th scope="row" role="rowheader"><code>SeeAllData=true</code> and other price books</th>
      <td role="cell"><span aria-hidden="true" class="limit-label">Impact</span>Local tests isolate only the standard price book in the documented cases.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">How to check</span>Run tests that read existing org records in Salesforce.</td>
      <td role="cell"><span aria-hidden="true" class="limit-label">Workaround</span>Create the records the test needs inside the test.</td>
    </tr>
  </tbody>
</table>

The sections below list the rest.

## API versions and hosted services

- Salesforce handles live OAuth, deployment and retrieval, hosted Tooling
  objects, approval routing, Experience Cloud configuration, and email,
  notification, and event delivery. Local event tests exercise the journal
  and subscribers. They cannot verify delivery timing in an org.
- The opt-in DataWeave engine runs scripts that transform CSV to typed Apex records.
  Check API-specific script syntax and broader formats in Salesforce.
- ConnectApi supports plain-text Account, Case, and Opportunity record feeds, Apex test registrations,
  and configured Einstein, CMS, and Commerce cart responses. Live ConnectApi services require Salesforce.
- The [local Slack preview](/guide/local-api-server#preview-an-apex-slack-app)
  runs project slash commands, shortcuts, and App Home. Hosted Slack setup and
  delivery require Salesforce and Slack.

### API versions are separate contracts {#api-versions-are-separate-contracts}

| Version axis | Current local contract |
| --- | --- |
| Apex source | 50.0-68.0 |
| Apex source below 50.0 | Unsupported. It runs as 50.0, with a notice |
| HTTP Execute Anonymous admission | Tooling GET 38.0–68.0, Tooling POST 65.0–68.0, native Apex SOAP 38.0–68.0 (legacy SOAP has its own rules) |
| CLI `glade exec` | Preserves the project source version without applying the HTTP gate |
| LWC bundles | 50.0-68.0. Bundles at 50.0-57.0 compile with 58.0 rules; 49.0 is accepted, not supported. See [LWC versions](/reference/lwc-support#api-versions) |
| Visualforce | 50.0-68.0 |
| Local HTTP endpoints | 60.0, 65.0, 66.0, 67.0, 68.0; default 65.0 |

A supported version does not mean a full copy of Salesforce.

A clean check or test on an older project does not make HTTP Execute Anonymous
eligible at that version. An HTTP endpoint version does not change source
semantics. Do not change project metadata merely to obtain a green result.
Keep Salesforce validation before you release.

## Unsupported diagnostics

`UnsupportedFeature` names a call Glade does not run, for example
`UnsupportedFeature: unsupported call "Search.unavailable local search/SOSL surface"`.
`GLADERUNTIME001` marks a body that the Apex parser accepts but the local VM
cannot lower. `glade check` can compile it. A local test run reports
`UnsupportedFeature`.

## Apex and test data

- A bare anonymous `@future` call runs inline.
- Asynchronous SOAP mocks cover string responses. Other response schemas and
  hosted SOAP transport are outside that path.
- Managed-package nested class lookup, reference-only object metadata, and
  commerce contract-resolution types have version- and context-specific coverage.
- Some hash codes, locale rules, and JSON edge cases follow specific captured
  inputs. Verify code that depends on uncaptured record shapes, locale aliases,
  or null JSON map keys in nested values.

## Permissions and sharing

- Some field-stripping and query errors differ from Salesforce. See [running user](/guide/modules#running-user).
- `glade exec` treats deployed permission sets that grant a field as assigned
  to the running administrator. Use `glade test` with `test.permissionSets`
  when a local test needs to control assignment.
- Anonymous record-access queries, permission-set muting, and some user-mode
  query and search errors have limited coverage. Check exact permission behavior
  with the users and profiles you deploy.

## Automation and queries

- Assignment rules cover selected Lead and Case metadata. Check before-delete Flows
  and action paths with currency variables in Salesforce. Formula precedence and
  action outputs have limited coverage. Anonymous Flow errors can omit Salesforce's per-run error ID.
- Duplicate rules cover selected same-object fuzzy methods and a limited
  cross-object mapping. Person Account rules, several mapped fields,
  fuzzy items under OR, and some standard fuzzy rules remain outside local
  coverage. See the [duplicate matching guide](https://github.com/glade-sh/glade/blob/main/docs/DUPLICATE_FUZZY_MATCHING.md)
  for the exact limits.
- An unlisted standard lookup can still honor `NULLS FIRST` or `NULLS LAST`
  where Salesforce ignores it. Only specific Account and Contacts query shapes
  reproduce Salesforce index order without `ORDER BY`.
- Plain text writes trim spaces and tabs for the covered fields. Check other
  control characters in Salesforce if your application relies on them. Project
  Address fields can read null when their component fields are unlinked.
- Translated SOQL and metadata matching cover specific fields and object
  shapes. Verify translations, package record types, and installed-package
  change events in Salesforce.

## LWC and Visualforce previews

- Use an org to verify Lightning Experience behavior, permissions, base
  components, and full UI API responses. Salesforce uses random IDs in some
  LWC record errors.
- Visualforce previews have local markup, lifecycle, and PDF limits.
  Server-relative links can remain relative locally and include the org
  host in Salesforce. Use an org to verify hosted rendering and exact PDF
  output.

## Verification limits

- Visualforce browser conformance checks require Node.js, Playwright, and
  Chromium.

For more detail, see the [catalog gap report](https://github.com/glade-sh/glade/blob/main/docs/KNOWN_GAPS.md),
the [known issues](https://github.com/glade-sh/glade/blob/main/docs/KNOWN-ISSUES.md)
and the [release notes](https://github.com/glade-sh/glade/blob/main/docs/RELEASE_NOTES.md).
