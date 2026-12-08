# Scheduled Apex job pause and resume at API 50

Salesforce CLI 2.159.7 captured two saved Apex tests in a fresh 30-day
Developer scratch org on a campaign Dev Hub on 2026-11-24, 04:02:59–04:03:37 UTC.
The capture harness verified both saved classes at API 50.0. It deleted
the org and verified the deletion.

`internal/apextest/testdata/conformance/scheduled_job_pause_resume/org.tsv`
records a job returning to `WAITING` after `resumeJobById`, and the
`PAUSED` and `WAITING` states after `pauseJobByName` and `resumeJobByName`.
The tests deliberately report these states through assertion failures.
The API 50.0 `pauseJobById` observation is in
`internal/apextest/testdata/conformance/apex_version_boundary_capture/org.tsv`.
The API 62.0 and 63.0 controls are the `PjProbe` rows in
`internal/apextest/testdata/conformance/apex_release_gates/org.tsv`.
