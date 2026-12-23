@IsTest private class L4Pay {
 static SObject mk(String t, Boolean loaded, Map<String,Object> v) { SObject s=Schema.getGlobalDescribe().get(t.toLowerCase()).newSObject(null,loaded); for(String k:v.keySet()) s.put(k,v.get(k)); return s; }
 static void go(List<SObject> rows, Boolean part) { String o; try { if(part) { List<String> x=new List<String>(); for(Database.SaveResult s:Database.insert(rows,false)) x.add(s.isSuccess()?'OK':s.getErrors()[0].getStatusCode()+':'+s.getErrors()[0].getMessage()+':'+s.getErrors()[0].getFields()); o=String.join(x,';'); } else { insert rows; o='OK'; } } catch(DmlException e) { o='DML '+e.getDmlType(0)+' idx'+e.getDmlIndex(0)+' '+e.getDmlFieldNames(0)+' '+e.getDmlMessage(0); } catch(Exception e) { o=e.getTypeName()+' '+e.getMessage(); } System.assert(false,'R|'+o); }
 static Id lead() { Lead l=new Lead(LastName='L',Company='C'); insert l; return l.Id; }
 static Id con() { Contact l=new Contact(LastName='L'); insert l; return l.Id; }
 static Id acc() { Account a=new Account(Name='P'); insert a; return a.Id; }
 static Id post() { FeedItem f=new FeedItem(ParentId=acc(),Body='b'); insert f; return f.Id; }
 static Id cv() { ContentVersion v=new ContentVersion(Title='t',PathOnClient='t.txt',VersionData=Blob.valueOf('x')); insert v; return v.Id; }
 static Id wt() { SObject s=mk('WorkThanks',false,new Map<String,Object>{'Message'=>'m','GiverId'=>UserInfo.getUserId()}); insert s; return s.Id; }
 static String pop(SObject row) { Map<String,Object> m=row.getPopulatedFieldsAsMap(); String o=''; for(String k:m.keySet()) o+=k+'='+String.valueOf(m.get(k))+','; return o; }
 static void one(SObject r, String mode) { String o; try { if(mode=='P') { Database.SaveResult s=Database.insert(r,false); o=s.isSuccess()?'OK':s.getErrors()[0].getStatusCode()+':'+s.getErrors()[0].getMessage()+':'+s.getErrors()[0].getFields(); } else if(mode=='A') { Database.insert(r); o='OK'; } else { insert r; o='OK'; } } catch(DmlException e) { o='DML '+e.getDmlType(0)+' idx'+e.getDmlIndex(0)+' '+e.getDmlFieldNames(0)+' '+e.getDmlMessage(0); } catch(Exception e) { o=e.getTypeName()+' '+e.getMessage(); } System.assert(false,'R|'+o); }
 static Id me() { return UserInfo.getUserId(); }
 static FeedComment tc(Id p) { return new FeedComment(FeedItemId=p,CommentBody='c'); }
 static SObject fc(Id p, Boolean l) { return mk('FeedComment',l,new Map<String,Object>{'FeedItemId'=>p,'CommentBody'=>'c'}); }
 static Id stock() { return Database.query('SELECT Id FROM CaseFeed ORDER BY Id LIMIT 1')[0].Id; }
 static Id other() { Profile p=[SELECT Id FROM Profile WHERE Name='Standard User']; User u=new User(ProfileId=p.Id,LastName='o',Alias='o',Email='o@example.invalid',Username='o'+Crypto.getRandomInteger()+'@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT'); System.runAs(new User(Id=UserInfo.getUserId())) { insert u; } return u.Id; }
 @IsTest static void PayGroup_plain_t() { go(new List<SObject>{mk('PayGroup',true,new Map<String,Object>{'Name'=>'x'}),mk('PayGroup',true,new Map<String,Object>{'Name'=>'x'})},true); }
 @IsTest static void PayGroup_pop_t() { SObject r=mk('PayGroup',true,new Map<String,Object>{'Name'=>'x'}); pop(r); go(new List<SObject>{r},true); }
 @IsTest static void PayGroup_get_t() { SObject r=mk('PayGroup',true,new Map<String,Object>{'Name'=>'x'}); Object g=r.get('OwnerId'); go(new List<SObject>{r},true); }
 @IsTest static void PayGroup_plain_f() { go(new List<SObject>{mk('PayGroup',true,new Map<String,Object>{'Name'=>'x'}),mk('PayGroup',true,new Map<String,Object>{'Name'=>'x'})},false); }
 @IsTest static void PayGroup_pop_f() { SObject r=mk('PayGroup',true,new Map<String,Object>{'Name'=>'x'}); pop(r); go(new List<SObject>{r},false); }
 @IsTest static void PayGroup_get_f() { SObject r=mk('PayGroup',true,new Map<String,Object>{'Name'=>'x'}); Object g=r.get('OwnerId'); go(new List<SObject>{r},false); }
 @IsTest static void PayGroup_show() { System.assert(false,'R|'+pop(mk('PayGroup',true,new Map<String,Object>{'Name'=>'x'}))); }
 @IsTest static void Group_plain_t() { go(new List<SObject>{mk('Group',true,new Map<String,Object>{'Name'=>'x'}),mk('Group',true,new Map<String,Object>{'Name'=>'x'})},true); }
 @IsTest static void Group_pop_t() { SObject r=mk('Group',true,new Map<String,Object>{'Name'=>'x'}); pop(r); go(new List<SObject>{r},true); }
 @IsTest static void Group_get_t() { SObject r=mk('Group',true,new Map<String,Object>{'Name'=>'x'}); Object g=r.get('OwnerId'); go(new List<SObject>{r},true); }
 @IsTest static void Group_plain_f() { go(new List<SObject>{mk('Group',true,new Map<String,Object>{'Name'=>'x'}),mk('Group',true,new Map<String,Object>{'Name'=>'x'})},false); }
 @IsTest static void Group_pop_f() { SObject r=mk('Group',true,new Map<String,Object>{'Name'=>'x'}); pop(r); go(new List<SObject>{r},false); }
 @IsTest static void Group_get_f() { SObject r=mk('Group',true,new Map<String,Object>{'Name'=>'x'}); Object g=r.get('OwnerId'); go(new List<SObject>{r},false); }
 @IsTest static void Group_show() { System.assert(false,'R|'+pop(mk('Group',true,new Map<String,Object>{'Name'=>'x'}))); }
 @IsTest static void WorkDemographic_plain_t() { go(new List<SObject>{mk('WorkDemographic',true,new Map<String,Object>{}),mk('WorkDemographic',true,new Map<String,Object>{})},true); }
 @IsTest static void WorkDemographic_pop_t() { SObject r=mk('WorkDemographic',true,new Map<String,Object>{}); pop(r); go(new List<SObject>{r},true); }
 @IsTest static void WorkDemographic_get_t() { go(new List<SObject>{mk('WorkDemographic',true,new Map<String,Object>{}).clone(false,true)},true); }
 @IsTest static void WorkDemographic_plain_f() { go(new List<SObject>{mk('WorkDemographic',true,new Map<String,Object>{}),mk('WorkDemographic',true,new Map<String,Object>{})},false); }
 @IsTest static void WorkDemographic_pop_f() { SObject r=mk('WorkDemographic',true,new Map<String,Object>{}); pop(r); go(new List<SObject>{r},false); }
 @IsTest static void WorkDemographic_get_f() { go(new List<SObject>{mk('WorkDemographic',true,new Map<String,Object>{}).clone(false,true)},false); }
 @IsTest static void WorkDemographic_show() { System.assert(false,'R|'+pop(mk('WorkDemographic',true,new Map<String,Object>{}))); }
 @IsTest static void ServiceResource_plain_t() { go(new List<SObject>{mk('ServiceResource',true,new Map<String,Object>{'Name'=>'x','RelatedRecordId'=>me()}),mk('ServiceResource',true,new Map<String,Object>{'Name'=>'x','RelatedRecordId'=>me()})},true); }
 @IsTest static void ServiceResource_pop_t() { SObject r=mk('ServiceResource',true,new Map<String,Object>{'Name'=>'x','RelatedRecordId'=>me()}); pop(r); go(new List<SObject>{r},true); }
 @IsTest static void ServiceResource_get_t() { SObject r=mk('ServiceResource',true,new Map<String,Object>{'Name'=>'x','RelatedRecordId'=>me()}); Object g=r.get('OwnerId'); go(new List<SObject>{r},true); }
 @IsTest static void ServiceResource_plain_f() { go(new List<SObject>{mk('ServiceResource',true,new Map<String,Object>{'Name'=>'x','RelatedRecordId'=>me()}),mk('ServiceResource',true,new Map<String,Object>{'Name'=>'x','RelatedRecordId'=>me()})},false); }
 @IsTest static void ServiceResource_pop_f() { SObject r=mk('ServiceResource',true,new Map<String,Object>{'Name'=>'x','RelatedRecordId'=>me()}); pop(r); go(new List<SObject>{r},false); }
 @IsTest static void ServiceResource_get_f() { SObject r=mk('ServiceResource',true,new Map<String,Object>{'Name'=>'x','RelatedRecordId'=>me()}); Object g=r.get('OwnerId'); go(new List<SObject>{r},false); }
 @IsTest static void ServiceResource_show() { System.assert(false,'R|'+pop(mk('ServiceResource',true,new Map<String,Object>{'Name'=>'x','RelatedRecordId'=>me()}))); }
 @IsTest static void Shipment_plain_t() { go(new List<SObject>{mk('Shipment',true,new Map<String,Object>{'ShipToName'=>'x'}),mk('Shipment',true,new Map<String,Object>{'ShipToName'=>'x'})},true); }
 @IsTest static void Shipment_pop_t() { SObject r=mk('Shipment',true,new Map<String,Object>{'ShipToName'=>'x'}); pop(r); go(new List<SObject>{r},true); }
 @IsTest static void Shipment_get_t() { SObject r=mk('Shipment',true,new Map<String,Object>{'ShipToName'=>'x'}); Object g=r.get('OwnerId'); go(new List<SObject>{r},true); }
 @IsTest static void Shipment_plain_f() { go(new List<SObject>{mk('Shipment',true,new Map<String,Object>{'ShipToName'=>'x'}),mk('Shipment',true,new Map<String,Object>{'ShipToName'=>'x'})},false); }
 @IsTest static void Shipment_pop_f() { SObject r=mk('Shipment',true,new Map<String,Object>{'ShipToName'=>'x'}); pop(r); go(new List<SObject>{r},false); }
 @IsTest static void Shipment_get_f() { SObject r=mk('Shipment',true,new Map<String,Object>{'ShipToName'=>'x'}); Object g=r.get('OwnerId'); go(new List<SObject>{r},false); }
 @IsTest static void Shipment_show() { System.assert(false,'R|'+pop(mk('Shipment',true,new Map<String,Object>{'ShipToName'=>'x'}))); }
 @IsTest static void EmailMessage_plain_t() { go(new List<SObject>{mk('EmailMessage',true,new Map<String,Object>{}),mk('EmailMessage',true,new Map<String,Object>{})},true); }
 @IsTest static void EmailMessage_pop_t() { SObject r=mk('EmailMessage',true,new Map<String,Object>{}); pop(r); go(new List<SObject>{r},true); }
 @IsTest static void EmailMessage_get_t() { go(new List<SObject>{mk('EmailMessage',true,new Map<String,Object>{}).clone(false,true)},true); }
 @IsTest static void EmailMessage_plain_f() { go(new List<SObject>{mk('EmailMessage',true,new Map<String,Object>{}),mk('EmailMessage',true,new Map<String,Object>{})},false); }
 @IsTest static void EmailMessage_pop_f() { SObject r=mk('EmailMessage',true,new Map<String,Object>{}); pop(r); go(new List<SObject>{r},false); }
 @IsTest static void EmailMessage_get_f() { go(new List<SObject>{mk('EmailMessage',true,new Map<String,Object>{}).clone(false,true)},false); }
 @IsTest static void EmailMessage_show() { System.assert(false,'R|'+pop(mk('EmailMessage',true,new Map<String,Object>{}))); }
 @IsTest static void PayGroup_getFreq() { SObject r=mk('PayGroup',true,new Map<String,Object>{'Name'=>'x'}); Object g=r.get('PayFrequency'); go(new List<SObject>{r},false); }
 @IsTest static void PayGroup_desc() { String o=''; Map<String,Schema.SObjectField> f=Schema.getGlobalDescribe().get('paygroup').getDescribe().fields.getMap(); for(String k:f.keySet()) { Schema.DescribeFieldResult d=f.get(k).getDescribe(); o+=d.getName()+(d.isCreateable()?'C':'')+(d.isNillable()?'N':'')+(d.isDefaultedOnCreate()?'D':'')+(d.isAccessible()?'A':'')+d.getDefaultValue()+';'; } System.assert(false,'R|'+o); }
}
