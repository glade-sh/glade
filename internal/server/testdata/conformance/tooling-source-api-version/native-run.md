# Tooling source API versions

2026-11-26, Developer scratch org

An SFDX source project with sourceApiVersion 68.0 deployed three Apex
classes, three Account before-insert triggers, three Visualforce pages, and
three Visualforce components in one Metadata API 68.0 deployment. Each kind
had one sidecar at 49.0, 62.0, and 68.0. The classes and triggers had empty
bodies and Active status. Each page named its same-version class as its
controller. The components used empty apex:component markup. The conformance
test reconstructs the project from the sources and sidecars in `cases.tsv`.

Tooling API 68.0 SOQL, executed separately for ApexClass, ApexTrigger,
ApexPage, and ApexComponent:

    SELECT Name, ApiVersion FROM <object> WHERE Name LIKE 'VfFloor%' ORDER BY Name

org.tsv records the matched fixture names and numeric ApiVersion values
reported by Salesforce alongside their input sidecar versions. Numeric
values are written with one decimal place. The scratch org was deleted after
the queries.
