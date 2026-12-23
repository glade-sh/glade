# Custom Address field without the org setting

Capture paths are relative to `internal/apextest/testdata/conformance/`.
`custom_address_field_data_type/org.tsv` holds 95 archived Salesforce
deploy receipts: five test methods of one bundle at each source API from
50.0 through 68.0. The bundle is the `address_location` project. Its
scratch definition is the default Developer shape without the custom Address
field setting. Every receipt fails the deploy. The CustomField component
`Account.Site__c` fails with `Invalid data type.`. The helper class, its
test class and the permission set then fail because the field is missing.

## Rule

`glade check` reports error `GLADEPROJECT008` with the message
`Invalid data type.` on the field's source file when all of these hold:

1. The field is declared in project source with `<type>Address</type>`,
   spelled exactly, and its name ends in `__c`.
2. The parent object is `Account`, the only parent object in the rows.
3. At least one scratch definition that Glade reads parses. No scratch
   definition names a `customAddressFieldSettings` block, and no settings
   source is named `CustomAddressField.settings-meta.xml`. The check covers
   the project root and every loaded dependency view.

Each matching field is reported once. A deploy result lists one failure per
component. The source API does not change the result.

- NATIVE custom-address-field-invalid-data-type custom_address_field_data_type/org.tsv:2 deploy 50.0
- NATIVE custom-address-field-invalid-data-type custom_address_field_data_type/org.tsv:18 deploy 66.0
- NATIVE custom-address-field-invalid-data-type custom_address_field_data_type/org.tsv:19 deploy 67.0
- NATIVE custom-address-field-invalid-data-type custom_address_field_data_type/org.tsv:20 deploy 68.0
- Enabled control: `address_location/org.tsv:14` (anonymous, 67.0). The
  same field deploys with `enableCustomAddressField: true`.
- Settings source control: `custom_address_fields/RUN-FACTS.txt`. The
  deploys succeed at 50.0 through 68.0 when the settings source is present.

Tests: `internal/gladecli/custom_address_field_type_check_native_test.go`.

## Merge-base behavior kept

The rows do not show these shapes. `glade check` keeps its merge-base
result for them, and each one is pinned by a test:

- a project with no readable scratch definition, or a definition that does
  not parse;
- an explicit `enableCustomAddressField: false`;
- an Address field on another standard object, such as Contact, or on a
  custom object;
- a type spelled in a different case, such as `address`;
- any other field type.

Only `glade check` (`runCheck`) applies the rule. `glade test`, anonymous
Apex, the server and the Visualforce and LWC hosts are unchanged. They do not
model metadata deploy failures.
