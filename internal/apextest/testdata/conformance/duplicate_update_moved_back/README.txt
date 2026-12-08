Duplicate-rule moved-back updates

R1 starts with email A and moves to B. R2 then takes A, and R1 attempts
to return to A. Both Contact duplicate rules match on exact LastName and
Email and allow inserts. The Block rule blocks matching updates. The
Report rule allows and reports them.

cases.tsv identifies the rule, edit route and transaction boundary. In
same, all writes share a transaction. In after_insert, R1 commits before
the move. In after_away, the move and R2's insert commit before the edit.

The routes include update, upsert by Id, a partial-success list, a swap,
and an after-save Flow that restores R1's email. The nonrule control edits
only Description while the records already match. The positive control
moves R1 to a third key held by R2.

Each case records ordered DML results, then reads the committed contacts
and duplicate-set memberships. Report cases repeat the committed read
after all edits. Members of each set are labeled by record role.
