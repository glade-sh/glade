@IsTest private class LookupObject {
@IsTest static void runObject() {
 Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
 for(String name : new List<String>{'PaymentGatewayProvider','ApexClass','Account','GateUnreal__c'}) {
  Schema.SObjectType token = types.get(name);
  if(token == null){System.debug('OBJECT/'+name+'/missing');continue;}
  Schema.DescribeSObjectResult d=token.getDescribe();
  System.debug('OBJECT/'+name+'/flags/'+JSON.serialize(new List<Boolean>{d.isAccessible(),d.isCreateable(),d.isUpdateable(),d.isDeletable(),d.isQueryable(),d.isSearchable(),d.isCustom(),d.isCustomSetting(),d.isDeprecatedAndHidden(),d.isFeedEnabled(),d.isMergeable(),d.isUndeletable()}));
 }
}
}