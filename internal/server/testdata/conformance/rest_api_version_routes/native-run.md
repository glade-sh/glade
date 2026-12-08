# REST route observations

The synthetic fixtures were run against Salesforce. See `org.tsv` for the
request API and observed status, response, or error for each case. The table
covers APIs 62.0 through 65.0.

The later continuation capture seeded 407 Accounts, issued a query or queryAll
at API 67.0 with a batch size of 200, and requested the remaining pages at
APIs 62.0, 63.0 and 64.0. The table records both remaining pages, including
record URL versions and the continuation URL prefix. The direct-read controls
queried Account by name, then read a present and a missing Account by ID.
