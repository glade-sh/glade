# Contact mailing country code on the named Apex route

Salesforce captures ran on 2026-11-30 from 07:05:29 to 07:05:39 UTC. Two fresh Developer scratch orgs used the same default administrator permissions and address settings. The sole definition difference was `features`, empty in `off.json` and containing `StateAndCountryPicklist` in `on.json`. Both scratch orgs were deleted and their removal verified with the Dev Hub.

Each org received seven copies of `AddressDescribe67.cls`. The class name suffix and its `.cls-meta.xml` API version varied together from 62 through 68. The project source API was 67.0 and the deployment used Metadata API 68.0. For each row in `cases.tsv`, `sf apex run --api-version <api> --file <script> --target-org <scratch>` invoked the recorded one-line script. The field lookup and iteration both ran inside the deployed class. These versions cover the supported Apex range. The report supplied no numeric controller API.

In `org.tsv`, `result` is the first debug line, either `missing` or the size of `getPicklistValues()`. The `values` column preserves every `getValue()` in describe order. The four booleans in `controls` record field presence for `LastName`, `MailingCountry`, `MailingStateCode` and `NoSuchAddressField__c`, in that order. With the feature enabled, the field returned 235 entries at each class API. With it disabled, the field-map lookup returned null.

## Pinned Glade comparison

At `e15f33b0d4587649bac58b319829bd2ef8fb708f`, `glade exec --project <fixture> --json '<class>.run();'` matched all 14 native rows, including value order and controls. Each project referenced its own `config/project-scratch-def.json` in `packageDirectories[].definitionFile`.

A second API 67.0 check kept the default definition disabled and placed the enabled definition at `shapes/address.json` in both projects. The project referencing that file through `definitionFile` returned 235. The project referencing the disabled default returned `missing`. Both matched the corresponding native row. The original controller's selected definition was unavailable for inspection.
