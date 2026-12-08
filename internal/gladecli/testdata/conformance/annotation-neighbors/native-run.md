# Annotation neighbor captures

Captured 2026-11-24 in a fresh Salesforce scratch org, using synthetic Apex
classes and an Account trigger. Each class was deployed separately with the
API version shown in `org.tsv`. The ordinary and `@IsTest` class routes are
both captured where applicable. `testFor` is itself a test-class annotation;
its referenced trigger was deployed before the probes. These are saved-class
compiler diagnostics; anonymous Apex cannot declare these top-level classes.
The scratch org was deleted after capture.
