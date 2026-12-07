# Automated process user-mode query

A fresh 30-day Developer scratch org on a campaign Dev Hub was created on
2026-11-24 UTC and deleted with deletion verified. Salesforce CLI 2.159.7 and
the campaign capture driver ran the synthetic test class at saved class APIs
65.0 and 66.0. A temporary CLI wrapper changed the driver's scratch-org
duration argument from one to 30 days. Both tests passed: each queries as the
AutomatedProcess user with WITH USER_MODE. The org-reported class versions and
outcomes are in the fixture's org.tsv.
