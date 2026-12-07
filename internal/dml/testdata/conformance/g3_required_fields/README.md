# G3 required-field enforcement

The five rows in `org.tsv` come from the advisor's November 24–25, 2026
captures at `ca7751d169115055a03fccabd993495380b0eac5`.

- `messaging-session-required-fields.md` supplies the session count at APIs
  50, 58, 62 and 68. Its API 68 status control isolates the two missing
  references when Status is supplied.
- `workplan-parentrecord-required.md` supplies the missing ParentRecordId at
  API 50. The later rows reached a separate integrity check after supplying
  the parent, so they do not establish a version boundary for the omission.

The assertions replay the decisive inserts through the DML engine. The grid's
aggregate assertion messages also contain independent setup and ordering facts.
