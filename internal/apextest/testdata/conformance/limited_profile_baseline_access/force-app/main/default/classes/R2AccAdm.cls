@IsTest private class R2AccAdm {
 @IsTest static void admin() {
Map<String,Object> o=new Map<String,Object>();
for(String kind:new List<String>{'BusinessHours','Holiday','ContentDocument','ContentVersion','Organization','Profile','Account'}) {
 Schema.SObjectType typ=Schema.getGlobalDescribe().get(kind); Schema.DescribeSObjectResult d=typ.getDescribe();
 List<Object> v=new List<Object>{d.isAccessible(),d.isCreateable(),d.isUpdateable(),d.isDeletable()};
 for(AccessType a:new List<AccessType>{AccessType.READABLE,AccessType.CREATABLE,AccessType.UPDATABLE,AccessType.UPSERTABLE}) { try { v.add(Security.stripInaccessible(a,new List<SObject>{typ.newSObject()}).getRemovedFields().size()); } catch(Exception p) { v.add(p.getTypeName()+'|'+p.getMessage()); } }
 o.put(kind,v);
}
System.assert(false,'R2|'+JSON.serialize(o));
 }
}
