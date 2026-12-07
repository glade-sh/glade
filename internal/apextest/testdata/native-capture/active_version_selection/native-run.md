# Active version selection

Captured on 2026-11-30 at 17:17 UTC in a fresh Developer Edition scratch
org with standard Salesforce Files, no namespace, and no optional features
requested. The two ContentVersion inserts create separate files. ProbeVersion__c
has a text name, a checkbox, an integer-valued Number field, and a Text(18)
payload reference. The scratch administrator had the deployed ProbeVersionAccess
permission set assigned before the run. At API 67.0 the initial run without
the assignment stopped at custom-row insertion on both Salesforce and Glade.

The fixture project contains the metadata and named Apex test source.
For the capture, three copies of the class had the numeric suffix 62, 67, or
68 in place of Test and matching class API metadata. For each API, both test
methods ran in three synchronous invocations. To reproduce using the retained
class name, set its class API version, deploy the project to a fresh scratch
org, assign the permission set, and run the class three times.

```sh
sf project deploy start --source-dir force-app --target-org "$scratch"
sf org assign permset --name ProbeVersionAccess --target-org "$scratch"
sf apex run test --class-names ProbeVersionSelectionTest --synchronous --api-version "$api" --target-org "$scratch" --json
```

Each method returns its observations through an intentional ObservationException.
The three stage columns in org.tsv preserve the native order. Each cell records
listed sequence numbers / explicitly selected payload reference / independently
queried file bytes / unfiltered latest sequence. The labels old and new represent
the two inserted payload IDs.

| Stage | Control | Native observation |
| --- | --- | --- |
| Tied | Rows 1 and 2 dated February 1, row 3 inactive and one day newer | Both active rows listed. Reversing insertion reversed their observed order. Adding Sequence__c DESC selected new and returned second. |
| Distinct | Move row 2 one day earlier, keeping row 3 newest | Listing 1,2. CreatedDate DESC took precedence over Sequence__c DESC. The payload query returned first. |
| Deactivated | Set row 1 inactive with dates and payload references in place | Only row 2 listed. The payload query returned second. |

The unfiltered query selected row 3 throughout. The tied observations establish
membership for this fixture and leave the order of equal keys unspecified.
The local comparison used `glade test --project . --class <class> --no-cache --json`
on build e15f33b0d4587649bac58b319829bd2ef8fb708f. Both methods matched at
all three class APIs with the same permission set configured in glade.yml.

A second Developer Edition scratch org captured the cutoff query at class and
request APIs 62.0, 67.0, and 68.0 through a named test and Execute Anonymous.
For each API, deploy the same class metadata and assign ProbeVersionAccess.
Run the effectiveCutoff method or run anonymous-cutoff.apex with sf apex run.

Both active rows have the same EffectiveAt__c DateTime and reference different
versions of the same file. The observation gives the selected payload bytes
and IsLatest for the default, NULLS FIRST, and NULLS LAST sort orders. It then
records the result for a date-only cutoff and the row counts for whole-second
and fractional DateTime cutoffs. Both routes reject the date-only cutoff with
a QueryException for the filter criterion type.
