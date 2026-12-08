# Saved Account child queries

The native grid in `org.jsonl` retains each diagnostic's component, line, column and full message for API 50.0 through 68.0. The archive reference in each row identifies the original capture. The linked fixture is `loose-31632ec5d80435d4aa4534aa` in `grid-retriage-int6/oracle-root/manifest-chunk-00.jsonl` at the same revision.

Salesforce rejected the selected test's `ContactPointOttSvcs` subquery at APIs 50.0 through 67.0 and emitted only companion diagnostics at 68.0. The selected deployment points to the opening bracket at line 3, column 22. Its SOQL excerpt points to column 28. The companion's missing `ProbeItems__r` subquery points to the opening bracket at line 14, column 21, and to SOQL column 60 in the excerpt. Both projections omit spaces after commas.

The archive included the two Apex companions in `internal/apextest/testdata/conformance/platform_relationships` and omitted their `LinkProbe__c` object and `Account__c` lookup. That lookup declares the child relationship `ProbeItems`. With the full fixture, `platform_relationships/org.tsv` rows 404, 1108 and 1820 record named-test success for `ProbeItems__r` at 62.0, 67.0 and 68.0. Row 1781 confirms that the named test can query `ContactPointOttSvcs` at 68.0. The separate `platform_relationships/api68_boundary/org.tsv` records both sides of the version boundary.

The second identified wrapper, `loose-b6db87c15784eabaa9a0d837`, also reads the child collection as an Apex member. At APIs 50–67 Salesforce rejected that read at line 5, column 66. At API 68 the read was available. The earlier replay matched every selected-class diagnostic for both identified wrappers, including the query and member locations. Its five residual diagnostics in each deployment came from the two companion classes that reference the omitted metadata. The historical component counts and native row locations for both wrappers are in `replay.tsv`.

U0041 remains open. The fold27 assignment reports eight probes and 92 differing pairs at APIs 50–67. The supplied probe accounts for 18 assigned pairs. Seven assigned IDs covering the other 74 pairs are unavailable. The related wrapper would account for 18 of those pairs if the fold27 keys confirm its membership. The ledger records NOT-REPRODUCED for the complete cluster.

## Isolated class and restored metadata controls

At `e1fb1013b70f58ca95f0298035739dd1aa4a852f` the deployment oracle replayed all four archived wrappers that include these two companion classes. Each wrapper body matched its repository Apex fixture, and each companion matched the archived source bytes. Each saved class and project used the API version of its capture. The comparison checked the full message, component, filename, line, column and number of occurrences.

| Probe | Archive chunk | Manifest line | Native lines for APIs 50–68 | Isolated class failures at APIs 50–67 | Isolated class failures at API 68 |
| --- | --- | ---: | --- | ---: | ---: |
| `loose-31632ec5d80435d4aa4534aa` | 00 | 69 | 1107–1125 | 1 | 0 |
| `loose-b6db87c15784eabaa9a0d837` | 08 | 117 | 1991–2009 | 2 | 0 |
| `loose-30c01d68a09cc647e58842ed` | 08 | 69 | 1100–1118 | 0 | 0 |
| `loose-ba8140a6cac66a03194cf18c` | 09 | 120 | 2017–2035 | 0 | 0 |

The isolated result matched the selected class's native diagnostics in all 76 comparisons. With the two companions present, each native deployment added six diagnostics. Glade matched the companion query error and omitted the other five. Restoring the repository's `LinkProbe__c.object-meta.xml` and `Account__c.field-meta.xml` to the supplied three-class package removed the companion query error at every API. Glade then reported exactly the selected-class failure at 50–67 and accepted the complete project at 68. The assignment supplies the first probe ID. Shared companion source identifies the other wrappers as controls, but does not establish their membership in U0041.

For the supplied probe, the earlier full-package replay omitted the same five companion diagnostics at every API from 50.0 through 68.0. `PlatformRelationshipNativeTest.cls:13` and `PlatformRelationshipProbe.cls:31` each account for two native diagnostics, one at the declaration of `LinkProbe__c` and one at its insert. The fifth is the read of `row.ProbeItems__r` at `PlatformRelationshipNativeTest.cls:16`. The classes and the lookup that supplies this relationship are in `internal/apextest/testdata/conformance/platform_relationships/`. These five diagnostics account for the complete residual on the supplied key. The seven outstanding probe assignments still require fold27 evidence.

## Full package regression

`TestSavedChildQueryDeployment` compares all compile errors for the archived wrapper and both companion classes against `org.jsonl`. It checks the component, source line, source column, full message and occurrence count. The captured results have seven diagnostics at APIs 50.0–67.0 and six at API 68.0. This covers the supplied key's 18 assignments and the API 68.0 control. U0041 remains open for the other 74 pairs.

The companion neighbor capture in `org.tsv` covers saved public classes, saved `@IsTest` classes and execute-anonymous at each API from 50.0 through 68.0. The archive's missing-object diagnostics also occur for a standalone self-constructor with field initializers and an insert on the next line. The missing custom child relationship rejects `.size()` on both a queried Account and an Account constructed without SOQL. Execute-anonymous reports the first compile problem in each probe. The three `.apex` files contain the bodies used on all three routes.

## Ordered deployment replay

At `113cb57aa14b9f2b0f34fd6be6a0af4f2d2d145e` the seven errors for the supplied probe at API 50.0 matched as a multiset. The deployment check emitted the companion's line 14 query after its line 16 member read and after both errors from the next class. Salesforce reported that query immediately after the two line 13 errors in the same class. This order difference also occurred at APIs 51.0 through 68.0.

At `b31a2a5dd4799523ce361f4aef825f8ac89272a6` all four three-class deployments in the table above matched their archived Salesforce errors in order at every API from 50.0 through 68.0. The 76 comparisons covered filenames, messages, source positions and repeated diagnostics. The supplied probe accounts for 18 of the 92 U0041 pairs. The remaining 74 assignments still require the fold27 keys.
