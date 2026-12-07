Map<String, Schema.SObjectType> allTypes = Schema.getGlobalDescribe();
List<String> fields = new List<String>{'AIInsightValue.SobjectType','AIRecordInsight.TargetSobjectType','CustodyChainEntry.ReferenceObjectApiName','CustodyItem.ReferenceItemObjectApiName','DataIntegrationRecordPurchasePermission.ExternalObject','DigitalVerificationSetup.ReferenceObjectApiName','ESignatureEnvelopeConfig.TargetObjectName','FieldPermissions.SobjectType','KnowledgeArticleVersion.ArticleType','ListView.SobjectType','ListViewChart.SobjectType','Macro.StartingContext','MacroInstruction.Target','Name.Type','NetworkActivityAudit.ParentEntityType','ObjectPermissions.SobjectType','RecAlrtDataSrcExpSetDef.ExpressionSetObject','RecentlyViewed.Type','RecordType.SobjectType','UserListView.SobjectType','WebLink.PageOrSobjectType'};
Set<String> wanted = new Set<String>{'Knowledge__kav','Knowledge__ka','Knowledge__Feed','Knowledge__ViewStat','Knowledge__VoteStat','Tab.Knowledge__kav'};
for (String path : fields) {
 List<String> parts = path.split('\\.');
 if (!allTypes.containsKey(parts[0])) { System.debug(path + '=NO_OBJECT'); continue; }
 Map<String, Schema.SObjectField> fm = allTypes.get(parts[0]).getDescribe().fields.getMap();
 if (!fm.containsKey(parts[1])) { System.debug(path + '=NO_FIELD'); continue; }
 List<String> found = new List<String>();
 for (Schema.PicklistEntry e : fm.get(parts[1]).getDescribe().getPicklistValues()) if (wanted.contains(e.getValue())) found.add(e.getValue() + ':' + e.getLabel() + ':' + e.isActive() + ':' + e.isDefaultValue());
 System.debug(path + '=' + String.join(found, ','));
}
