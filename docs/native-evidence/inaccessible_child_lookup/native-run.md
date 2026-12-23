# Inaccessible child lookup

At source API 68.0, a saved Apex test ran a dynamic user-mode query against
a visible parent. Its child subquery selected Id and Name. The running
user could read both selected fields but lacked access to the lookup that
defines the child relationship. Salesforce reported the missing relationship
and included the lookup field in `QueryException.getInaccessibleFields()`.

`internal/apextest/testdata/conformance/c11sharing_child_denied/org.tsv` line 4
records the sanitized outcome from C line 140068.
C line 97185 confirms the same exception for the companion query when
no child is visible. The API 62.0 and 67.0 controls are in lines 2 and 3.
The API 50.0 and 61.0 observations in lines 5 and 6 come from C lines
108605 and 108616. The same source recorded the same diagnostic and field
map at every intermediate API through 68.0.
