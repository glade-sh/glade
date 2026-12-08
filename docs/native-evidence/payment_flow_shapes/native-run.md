# Payment request references declared as Id

On 2026-11-25, a fresh Developer scratch org with OrderManagement and
PaymentPlatform ran the committed synthetic probes from 18:13 to 18:14 UTC.
The Salesforce CLI selected API 62.0 or 67.0 for anonymous execution. Each
deployed test class had the corresponding Apex metadata API version.

Capture, referenced refund, and authorization reversal declarations with a
Double amount and an Id reference compiled in both routes. Anonymous execution
raised `System.UnsupportedOperationException` at each request declaration.
Direct `@IsTest` methods constructed each request and verified its amount and
the String value of its reference. The results are in
[`org.tsv`](../../../internal/apextest/testdata/conformance/payment_flow_shapes/org.tsv).
The input used a synthetic Id and required no data changes or callouts.

The scratch org was deleted and its absence was verified with the Salesforce CLI.
