# Capture request: REST list view describe columns (glade-dx INT-01)

No native row covers `GET /services/data/vXX.X/sobjects/<Object>/listviews/<id>/describe`.
Glade now emits `columns[]` as objects carrying `fieldNameOrPath`, `label`, `sortable` and
`hidden: false` for the list view's own columns, because the glade-dx INT-01 native answer
fixes `hidden: false` on the visible columns. Every other column key is unverified.

## Probe

1. Scratch org, API 62.0 and 67.0 (and the 50.0-68.0 window if cheap).
2. Deploy custom object `DxWorkItem__c` with:
   - global value set `DxWorkStages` (values `Open` default, `Closed`);
   - required restricted picklist `DxWorkStage__c` on that value set;
   - text field `DxWorkResolution__c`;
   - list view `DxWorkOpen` (label `Open Work Items`, columns `NAME` and `DxWorkStage__c`,
     filter `DxWorkStage__c equals Open`, filterScope `Everything`).
3. `GET /services/data/vXX.X/sobjects/DxWorkItem__c/listviews`; record the view id.
4. `GET /services/data/vXX.X/sobjects/DxWorkItem__c/listviews/<id>/describe`, once with the
   15-character and once with the 18-character id.

## Record

- The full `columns[]` array in order: for each entry every key and value
  (`ascendingLabel`, `descendingLabel`, `fieldNameOrPath`, `hidden`, `label`, `searchable`,
  `selectListItem`, `sortDirection`, `sortIndex`, `sortable`, `type`, any others).
- Which hidden columns Salesforce adds (for example `Id`, `CreatedDate`, `LastModifiedDate`,
  `SystemModstamp`) and their position.
- The top-level keys and values: `id`, `orderBy`, `query`, `relatedEntityId`, `scope`,
  `scopeEntityId`, `sobjectType`, `whereCondition`.
- Whether the 15- and 18-character ids return identical bodies.
