Native provenance for `internal/apextest/testdata/conformance/formula_eval_result_length`.

Salesforce Developer scratch org (campaign Dev Hub pool), capture date
2026-11-23 UTC, sf @salesforce/cli/2.159.7; every org was deleted and
verified gone after its run (RUN-FACTS.txt in the fixture).

Route: anonymous Apex at API 62.0 and 67.0. Two runs: the main run
(15 rows) and a follow-up run for the `s` control row in its own org,
after the main rerun's `s.apex` had been accidentally overwritten by a
one-line source file (that row recorded no marker and is not committed);
the committed `s` rows come from the follow-up run.

Probes (one file per row): build a FormulaEval instance with return type
STRING and a single quoted-literal expression, evaluate it against a bare
`Account`, and report the evaluated string's length (`v`), first char
(`f`), last char (`l`), the expression length (`n`) and null-ness (`z`) as
`CAPTURE|evalLength|{json}`. The `t3899` probe ends its literal in `Z`
to show which part of the result survives; the `c3805` probe
concatenates two 1,899-character literals to show the cap applies to the
evaluated result, not per literal.

Native rows (identical at 62.0 and 67.0):

- literal 1,299 and 1,300 evaluate to their full length;
- literal 1,301, the 3,897/3,898-character literals, the `Z`-tailed
  literal and the concatenation of two 1,899-character literals all
  evaluate to exactly 1,300 characters, first char `a`, last char `a`
  for the all-`a` probes — the surviving text is the result's first
  1,300 characters.

This closes the round-2 L-01 lead: the archived C13 `v:1300` rows
matched this fixture's exact probe source byte for byte (verified
against the archived request.json in the c12-c13 static followup ZIP),
so capture drift is disproven and the cap is platform behavior. It is
the documented "maximum displayed characters after an evaluation of a
formula expression: 1,300" (Salesforce Help, general allocations and
`sf.formula_field_limits`), observed here on the FormulaEval STRING
return path. The committed `formula_expression_length` fixture's
3,899/3,900 rows record the same answer (v=1300).
