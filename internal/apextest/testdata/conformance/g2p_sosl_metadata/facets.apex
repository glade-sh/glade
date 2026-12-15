Map<String,List<Object>> result=new Map<String,List<Object>>();
Set<String> names=new Set<String>{'Account','Quote','QuoteTemplateRichTextData','AccountChangeEvent','AccountCleanInfoChangeEvent','AccountContactRoleChangeEvent','ContactChangeEvent','ContentVersionChangeEvent','ContractChangeEvent','ProcessInstanceChangeEvent','ProcessInstanceStepChangeEvent','Product2ChangeEvent','QuoteChangeEvent','QuoteLineItemChangeEvent','WorkAccessChangeEvent'};
for (String term:new List<String>{'Account*','Contact*','Content*','Contract*','Process*','Product*','Quote*','Access*','Work*'}){
 String q='FIND '+String.fromCharArray(new List<Integer>{39})+term+String.fromCharArray(new List<Integer>{39})+' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName,Id,IsQueryable,IsRetrieveable,IsSearchable,IsCustomizable) LIMIT 100';
 for(SObject row:Search.query(q)[0]){
  String key=(String)row.get('QualifiedApiName');
  if(names.contains(key)) result.put(key,new List<Object>{row.get('Id'),row.get('IsQueryable'),row.get('IsRetrieveable'),row.get('IsSearchable'),row.get('IsCustomizable')});
 }
}
System.debug(JSON.serialize(result));
