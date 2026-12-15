# DataWeave CSV to typed Apex records

A fresh Salesforce Developer scratch org ran the owned
[typed CSV fixture](../../../testdata/local-tests/dataweave-typed) on November
29, 2026. Each copy used that row's API version for both the test class and
the DataWeave resource. The copies used distinct Apex class and resource names
so that all three versions could be deployed and run together.

The test uses the generated script constructor, executes the CSV transform,
casts the result to a list of Contact records, and checks row count, order,
a quoted field containing a comma, and email. All three methods passed.

On December 8, 2026, the same saved test passed in a Developer scratch
org at APIs 50.0 through 61.0 and 63.0 through 66.0, with both resources
pinned to the caller version.
