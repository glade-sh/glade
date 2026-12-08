# Native evidence for duplicate matching

A native observation records an API version, an execution route and a case. Some
captures also distinguish a repeat. A single case can contain thousands of ordered
candidate–stored-record pairs. To resolve a pair, use the case inputs and the
stored-record index in its observation. A missing member can establish a negative
verdict only for a stored record known to have been indexed. A returned member's
confidence belongs to the entire matching rule.

| Rule shape | Native case IDs or panels | What they measure |
|---|---|---|
| Standard Account | `Standard.Account.*`, `Standard.Field.Account.*`, `Standard.Shapes.Account.*`, `Holdout.Structure.Account`, `Holdout.Field.Account.*` | Name and locality path, website and address or phone path, blanks, field grades, structure holdout. |
| Standard Contact and Lead | `Standard.Contact.*`, `Standard.Lead.*`, their `Standard.Field.*`, `Standard.Shapes.*`, `Holdout.Structure.*` and `Holdout.Field.*` cases | Names with email, phone, or company/account and corroborating fields, blank fields, email domains, field grades. |
| Standard cross-object | `Standard.Cross.ContactToLead`, `Standard.Cross.LeadToContact` | Each direction has a separate observation. |
| Contact with fuzzy items under OR | `Custom.EmailOrLast`, `Custom.OrFLP` and their holdouts, `C1.Keight.*`, `edit_gate` groups `editR4Alert` and `editR4Block` | Exact Email OR Last Name, (First Name AND Last Name) OR Phone, (First Name AND Last Name) OR exact Email, and exact Email OR Phone. |
| Account with fuzzy items under OR | `Custom.OrNameCity`, `Custom.MixOr` and their holdouts | Company Name OR City, and Company Name AND (City OR ZIP). |
| Three fuzzy items in conjunction | `Custom.Three`, `Holdout.Custom.Three`, `multi` panel, `C1.Kseven.*`, `C1.Knine.*` | Account Company Name AND Street AND City, Contact First Name AND Last Name AND Phone, and Lead First Name AND Last Name AND Company Name. |
| Two fuzzy items | `Custom.FirstLast`, `Holdout.Custom.FirstLast`, `P4.MULTI.NameCity` | Contact First Name and Last Name, Account Company Name and City. |
| Custom Person Account | `Custom.PersonAccount`, `Holdout.Custom.PersonAccount`, plus the Person Account save and evaluation rows below | Subtype, rule activation, matching and save behavior. |
| Rule-specific match keys | `C1.*`, `B2.*` in `duplicate_rule_match_keys` | Rule structure, keys and raw contributions to confidence. |
| Custom field methods | Field, `Probe*`, `P4.*`, `N4.*` and `Holdout*` rows in `duplicate_fuzzy_matching`, plus the method-specific panels below | First Name, Last Name, Company Name, Phone, City, Street, ZIP and Title. |
| Metaphone 3 and surname distance | `N4.LN.Var.*`, `P4.LN.*`, surname holdouts, keyboard and substitution panels | Directed memberships and rule confidences. Both keyboard distance and phonetic comparison can contribute to these rows. |
| Company Syllable Alignment | `Company.Syllable.SY1.01–35`, `SY2.01–14`, `Holdout.Syllable.SY3.01–12`, `SY4.01–08`, and `company_name_fit` | Company pairs, directionality, suffixes, spelling changes and confidence. The public example gives an algorithm score. Native rows return a rule confidence. |

## Native row index

Each link covers every data row in the file. Counts include repeats and routes.
The two count columns use the recorded API, so a panel captured only at 67.0
adds no evidence at 62.0. The source keys under the tables enumerate individual
observations without expanding the pair matrices. Case manifests, residual lists
and agreement bounds are local replay material.

### Apex fixtures

| Shape | 62.0 rows | 67.0 rows | Native observations |
|---|---:|---:|---|
| Standard equations, cross-object, custom OR and three items, Person Account, company syllables | 59 | 142 | [duplicate_standard_rules](../internal/apextest/testdata/conformance/duplicate_standard_rules/org.tsv) |
| Field-method pair matrices and name dictionaries | 31 | 406 | [duplicate_fuzzy_matching](../internal/apextest/testdata/conformance/duplicate_fuzzy_matching/org.tsv) |
| Custom and standard first-name key selection | 1436 | 1436 | [duplicate_rule_match_keys](../internal/apextest/testdata/conformance/duplicate_rule_match_keys/org.tsv) |
| First and last names, companies, streets, titles and three-item rules | 80 | 80 | [duplicate_fuzzy_panels](../internal/apextest/testdata/conformance/duplicate_fuzzy_panels/org.tsv) |
| Standard and custom Find/save, upserts, surname holdouts, Person Accounts | 130 | 130 | [duplicate_save_behavior](../internal/apextest/testdata/conformance/duplicate_save_behavior/org.tsv) |
| DML actions, headers, errors and reports | 60 | 60 | [duplicate_enforcement](../internal/apextest/testdata/conformance/duplicate_enforcement/org.tsv) |
| Member fields, cross-object mapping, rule order, update gates and reports | 98 | 98 | [duplicate_runtime_behavior](../internal/apextest/testdata/conformance/duplicate_runtime_behavior/org.tsv) |
| Account overflow, cutoffs and indexing | 154 | 154 | [duplicate_rule_evaluation/account_overflow](../internal/apextest/testdata/conformance/duplicate_rule_evaluation/account_overflow/org.tsv) |
| Changed fields, update and upsert | 56 | 56 | [duplicate_rule_evaluation/edit_gate](../internal/apextest/testdata/conformance/duplicate_rule_evaluation/edit_gate/org.tsv) |
| Person Account activation, identity and batch searches | 56 | 56 | [duplicate_rule_evaluation/person_rules](../internal/apextest/testdata/conformance/duplicate_rule_evaluation/person_rules/org.tsv) |
| Record visibility and matching-field access | 174 | 174 | [duplicate_rule_evaluation/sharing](../internal/apextest/testdata/conformance/duplicate_rule_evaluation/sharing/org.tsv) |
| Equal rounded confidence and returned member order | 4 | 4 | [duplicate_fuzzy_tie_order](../internal/apextest/testdata/conformance/duplicate_fuzzy_tie_order/org.tsv) |
| Public-default Lead duplicate action | 1 | 1 | [duplicate_public_defaults](../internal/apextest/testdata/conformance/duplicate_public_defaults/org.tsv) |
| DuplicateRecordSet rule reference validation | 2 | 2 | [duplicate-record-set-rule-validation](../internal/apextest/testdata/conformance/duplicate-record-set-rule-validation/org.tsv) |

### DML scorer fixtures

| Shape | 62.0 rows | 67.0 rows | Native observations |
|---|---:|---:|---|
| Company name variants, numbered names, vowel and suffix boundaries | 304 | 304 | [company_name_fit](../internal/dml/testdata/company_name_fit/org.tsv) |
| Custom and standard Phone, City and ZIP | 108 | 108 | [phone_city_zip](../internal/dml/testdata/phone_city_zip/org.tsv) |
| Phone letters and keypad normalization | 16 | 16 | [phone_keypad](../internal/dml/testdata/phone_keypad/org.tsv) |
| Standard first-name corroboration | 8 | 8 | [conformance/standard_first_names](../internal/dml/testdata/conformance/standard_first_names/org.tsv) |
| Standard Contact and Lead surname keyboard panels A–I | 248 | 248 | [conformance/surname_keyboard](../internal/dml/testdata/conformance/surname_keyboard/org.tsv) |
| Standard Contact and Lead surname substitution panels J–K | 256 | 256 | [conformance/surname_substitution](../internal/dml/testdata/conformance/surname_substitution/org.tsv) |
| Custom and standard first-name alias keys | 20 | 20 | [conformance/fuzzy_first_alias_keys](../internal/dml/testdata/conformance/fuzzy_first_alias_keys/org.tsv) |
| Custom first-name initials | 4 | 4 | [conformance/fuzzy_first_initials](../internal/dml/testdata/conformance/fuzzy_first_initials/org.tsv) |
| Surname keyboard-neighbor pairs | 8 | 8 | [conformance/fuzzy_keyboard_neighbors](../internal/dml/testdata/conformance/fuzzy_keyboard_neighbors/org.tsv) |
| Custom name keys, initials, suffixes and keyboard distance | 84 | 84 | [conformance/fuzzy_name_keys](../internal/dml/testdata/conformance/fuzzy_name_keys/org.tsv) |
| Six keyboard panel groups, including blind panels | 168 | 168 | [conformance/duplicate_fuzzy_panels](../internal/dml/testdata/conformance/duplicate_fuzzy_panels/org.tsv) |
| Name and phone shapes, canaries and boundary controls | 120 | 120 | [conformance/fuzzy_residual_panels](../internal/dml/testdata/conformance/fuzzy_residual_panels/org.tsv) |
| Street edit and section scores | 76 | 76 | [conformance/fuzzy_street_c4](../internal/dml/testdata/conformance/fuzzy_street_c4/org.tsv) |
| Street normalization and match keys | 160 | 160 | [conformance/fuzzy_street_c5](../internal/dml/testdata/conformance/fuzzy_street_c5/org.tsv) |
| Street spelling, number, suffix and suite controls | 360 | 360 | [conformance/fuzzy_street_c8](../internal/dml/testdata/conformance/fuzzy_street_c8/org.tsv) |
| Street parsing boundaries and script controls | 64 | 64 | [conformance/fuzzy_street_c9](../internal/dml/testdata/conformance/fuzzy_street_c9/org.tsv) |
| Ordinals and compound street numbers | 144 | 144 | [conformance/fuzzy_street_c10](../internal/dml/testdata/conformance/fuzzy_street_c10/org.tsv) |
| Title variants and control panels | 112 | 112 | [conformance/fuzzy_title_variant](../internal/dml/testdata/conformance/fuzzy_title_variant/org.tsv) |

To list every row in the two tables, run this at the repository root. The output
identifies the file and line, followed by the identifying columns in source order.
For example, `Custom.Three` identifies a case and `62.0 / anonymous`
identifies which observation of it to read.

```sh
rg -o '\.\./internal/[^)]*/org\.tsv' docs/DUPLICATE_MATCHING_EVIDENCE.md |
while IFS= read -r source; do
  awk -F '\t' '
    NR == 1 {
      for (i = 1; i <= NF; i++)
        if ($i ~ /^(api|route|repeat|id|group|method|case)$/) keys[++n] = i
      next
    }
    {
      printf "%s:%d", FILENAME, FNR
      for (i = 1; i <= n; i++) printf "\t%s", $keys[i]
      print ""
    }
  ' "${source#../}"
done
```

### Matching on other Apex routes

These files also carry native observations of duplicate detection. The selector
is the case ID or method unless the entry covers the entire fixture. Counts
include the API versions and routes present in the linked directory.

| Route | Rows | Native observations and selector |
|---|---:|---|
| Duplicate rules within transactions | 20 | [platform_transaction_paths/duplicate_rules](../internal/apextest/testdata/conformance/platform_transaction_paths/duplicate_rules), all `org.tsv` rows |
| Extended transaction actions and reports | 56 | [platform_transaction_paths/capture_extensions/duplicate_rules](../internal/apextest/testdata/conformance/platform_transaction_paths/capture_extensions/duplicate_rules), all `org.tsv` rows |
| Upsert and duplicate detection | 96 | [upsert_duplicate_native](../internal/apextest/testdata/conformance/upsert_duplicate_native), all `org.tsv` rows |
| Upsert actions and committed reports, including default-version capture | 89 | [upsert_duplicate_review](../internal/apextest/testdata/conformance/upsert_duplicate_review), all `org.tsv` rows |
| DML headers and actions | 112 | [dml_policies/native](../internal/apextest/testdata/conformance/dml_policies/native), `duplicate_*` |
| Batch DML, upsert and triggered DML | 44 | [dml_policies/routes/native](../internal/apextest/testdata/conformance/dml_policies/routes/native), `batch_*`, `upsert_*`, `trigger_duplicate` |
| Flow, trigger, assignment and change-event effects | 52 | [automation_residual_paths](../internal/apextest/testdata/conformance/automation_residual_paths), `dup*` and `cdcDup*` |
| Duplicate error members on update | 32 | [update_error_messages](../internal/apextest/testdata/conformance/update_error_messages), `duplicate_*` |
| Mixed insert with duplicate | 4 | [setup_insert_row_refusal](../internal/apextest/testdata/conformance/setup_insert_row_refusal), `PIMixedDuplicate-*` |
| Standard Account address projections | 4 | [address_location_review](../internal/apextest/testdata/conformance/address_location_review), `DUPLICATE_SHADOW` |
| FindDuplicates list inputs and signatures | 6 case IDs | [dml_transactions.json](../internal/apextest/testdata/conformance/dml_transactions.json), `R240–R243`, `C019–C020` |

The indexing repeats in `duplicate_rule_evaluation` include nondeterministic
committed and overflow searches. The capture retains those observations and
the replay documents the exclusions and residuals. [Duplicate rule evaluation](DUPLICATE_RULE_EVALUATION.md)
