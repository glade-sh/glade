# Components named with a namespace the org does not have

Capture paths are relative to `internal/apextest/testdata/conformance/`.
`foreign_namespace_component_deploy/org.tsv` holds 57 archived Salesforce
deploy rows at each source API from 50.0 through 68.0. The org is a default
Developer scratch org: the definition has `orgName` and `edition` only, the
org namespace is empty and no package is installed.

- Rows 2-39, route `deploy`, bundle `subscriber`. The sources of
  `standard_parent_routes/managed/project` deploy with one test class. The
  custom object `gladens003__ParentRouteTwin__c` and the custom field
  `Contact.gladens001__ParentRouteValue__c` each fail.
- Rows 40-58, route `deploy-check-only`, bundle `object-only`. The custom
  object and its lookup field deploy alone. The custom object fails.

The message is the same in every row, with two spaces after the first
period:

`Cannot create a new component with the namespace: <namespace>.  Only components in the same namespace as the organization can be created through the API`

The object's own lookup field has no component result in any row.

## Rule

`glade check` reports error `GLADEPROJECT009` with that message on the
component's source file when all of these hold:

1. The project source API is 50.0 through 68.0.
2. The project is the consuming project. `sfdx-project.json` declares no
   namespace. The project declares no managed package dependency, external
   namespace or package shim.
3. The scratch definitions Glade reads describe the plain Developer shape,
   and each has only the keys `orgName` and `edition`. `glade.yml` names no
   org features.
4. The component is declared in project source and is a custom object named
   `<namespace>__<name>__c`, or a custom field named `<namespace>__<name>__c`
   on `Contact`.
5. The source has exactly one such custom object and at most one such
   `Contact` field.

The custom object is reported first, then the field. The diagnostic has no
position. The receipts' line and column are in the Metadata API file the
deploy staged, not in the source file.

- NATIVE foreign-namespace-component foreign_namespace_component_deploy/org.tsv:2-3 deploy 50.0
- NATIVE foreign-namespace-component foreign_namespace_component_deploy/org.tsv:34-35 deploy 66.0
- NATIVE foreign-namespace-component foreign_namespace_component_deploy/org.tsv:36-37 deploy 67.0
- NATIVE foreign-namespace-component foreign_namespace_component_deploy/org.tsv:38-39 deploy 68.0
- NATIVE foreign-namespace-component foreign_namespace_component_deploy/org.tsv:40-58 deploy-check-only 50.0-68.0
- Accepted control: `standard_parent_routes/managed/org.tsv:2-5` (anonymous
  and isTest, 62.0 and 67.0). The same sources deploy and run in an org that
  has namespace `gladens003` and the `gladens001` package.

Tests: `internal/gladecli/foreign_namespace_component_check_native_test.go`.

## Merge-base behavior kept

The rows do not show these shapes. `glade check` keeps its merge-base
result for them, and each one is pinned by a test:

- a project with no scratch definition, one that does not parse, another
  edition, or a definition with any key besides `orgName` and `edition`;
- org features in `glade.yml`;
- a project namespace, the same as the prefix or different;
- declared external namespaces;
- source API 49.0;
- a namespaced field on another standard object or on a local custom object;
- a namespaced `__mdt` or `__e` object;
- a namespaced `Contact` field without a namespaced custom object;
- two namespaced custom objects, or two namespaced `Contact` fields.

## Not modeled

- The 14 Apex class errors of the `subscriber` receipts
  (`docs/native-evidence/fixture-companion-deployment/diagnostics.tsv:4-19`).
  Glade resolves an unknown `<namespace>__<name>__c` type as a package type,
  so the classes still compile. That is a separate rule.
- `glade test`, anonymous Apex, the server and the Visualforce and LWC hosts.
  They do not model metadata deploy failures. Tests pin the test and
  anonymous routes at 50.0, 62.0, 67.0 and 68.0.

Only `glade check` (`runCheck`) applies the rule.
