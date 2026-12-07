@IsTest private class SearchFieldV68 {
 static void observe(String returningClause) {
  Object observation;
  try {
   List<List<SObject>> groups=Search.query('FIND \'quotednumericnomatch\' IN ALL FIELDS RETURNING Account('+returningClause+')');
   observation=groups[0].size();
  } catch(Exception e) { observation=new Map<String,Object>{'type'=>e.getTypeName(),'message'=>e.getMessage()}; }
  System.assert(false,'OBS|'+JSON.serialize(observation));
 }
 @IsTest static void quotedFilter() { observe('Id WHERE Note__c = \'3\''); }
 @IsTest static void standardFilter() { observe('Id WHERE Name = \'3\''); }
 @IsTest static void projectedField() { observe('Id,Note__c'); }
 @IsTest static void unquotedFilter() { observe('Id WHERE Note__c = 3'); }
}
