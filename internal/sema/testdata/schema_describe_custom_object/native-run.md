# Saved custom object describe references

On 2026-12-02 Salesforce checked each class at every source API from 50.0 through 68.0. Each check used Salesforce CLI project deploy start with --dry-run and NoTestRun against a fresh Enterprise scratch org. The capture retained ApexClass component successes and failures, including the compiler's line, column and message.

The cases table identifies the exact sources. RtInst62Test and RtInst67Test were compiled without their managed package. The schema control project deployed OrchardGate__c in the same request as SchemaLookup and UnavailableLookup. UnknownGate__c was absent. GateSchemaControl used the standard Account object. Each capture org was deleted and its removal verified against the creating Dev Hub.

The original fixture also records successful installed-package observations in internal/apextest/testdata/conformance/record_type_installed/org.tsv. The separate deployment rows here exercise the absent-package condition.

The base CLI ran the test without the package at all 19 versions. After the compiler change, the CLI reported the same error at line 4, column 61 for both RtInst62Test and RtInst67Test at each version. With the managed package loaded from the fixture's dep project, RtInst62Test reached its record-type observation at every version.

On 2026-12-03 Salesforce CLI checked Gate.cls with a separate dry-run deployment at each source API from 50.0 through 68.0 in a Developer scratch org with NoTestRun. Each deployment reported both reads on line 1, at columns 83 and 120. The creating Dev Hub confirmed deletion of the scratch org.
