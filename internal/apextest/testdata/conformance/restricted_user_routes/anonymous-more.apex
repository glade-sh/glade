  Map<String,Object> o=new Map<String,Object>();
  Map<String,Schema.SObjectType> g=Schema.getGlobalDescribe();
  for(String k:new List<String>{'RtPlain__c','RtSet__c','RtMd__mdt','RtEv__e','Account','Opportunity','Campaign','Lead','Product2','Pricebook2','Contract','Order','Asset','Solution','Event','Task','User','Document','Idea','Individual','ContentVersion'}) {
   Schema.SObjectType t=g.get(k); if(t==null) { o.put('d.'+k,'absent'); continue; }
   Schema.DescribeSObjectResult d=t.getDescribe();
   String s=''; for(Boolean b:new List<Boolean>{d.isAccessible(),d.isCreateable(),d.isUpdateable(),d.isDeletable(),d.isQueryable()}) s+=b?'1':'0';
   o.put('d.'+k,s);
  }
  for(String k:new List<String>{'RtSet__c.Val__c','RtMd__mdt.Val__c','RtEv__e.Txt__c','RtPlain__c.Name','RtPlain__c.Open__c'}) {
   List<String> p=k.split('\\.'); Schema.SObjectType t=g.get(p[0]); Schema.SObjectField x=t==null?null:t.getDescribe().fields.getMap().get(p[1]);
   if(x==null) { o.put('f.'+k,'absent'); continue; }
   Schema.DescribeFieldResult f=x.getDescribe(); o.put('f.'+k,(f.isAccessible()?'1':'0')+(f.isCreateable()?'1':'0')+(f.isUpdateable()?'1':'0'));
  }
  Map<String,List<String>> made=new Map<String,List<String>>{'plain'=>new List<String>{'RtPlain__c'},'open'=>new List<String>{'RtPlain__c','Open__c'},'note'=>new List<String>{'RtPlain__c','Note__c'},'account'=>new List<String>{'Account'},'setting'=>new List<String>{'RtSet__c','Val__c'}};
  for(String k:made.keySet()) {
   List<String> p=made.get(k); Schema.SObjectType t=g.get(p[0]); if(t==null) { o.put('insert-user-'+k,'absent'); o.put('insert-class-'+k,'absent'); continue; }
   for(String m:new List<String>{'user','class'}) {
    Savepoint sp=Database.setSavepoint();
    try { SObject r=t.newSObject(); r.put('Name','x'); if(p.size()>1) r.put(p[1],'y'); if(m=='user') Database.insert(r,AccessLevel.USER_MODE); else insert r; o.put('insert-'+m+'-'+k,'ok'); } catch(Exception e) { o.put('insert-'+m+'-'+k,e.getTypeName()+'|'+e.getMessage()); }
    Database.rollback(sp);
   }
  }
  for(String m:new List<String>{'update','delete'}) {
   Schema.SObjectType t=g.get('RtPlain__c'); if(t==null) { o.put(m+'-user-plain','absent'); continue; }
   Savepoint sp=Database.setSavepoint();
   try { SObject r=t.newSObject(); r.put('Name','x'); r.put('OwnerId',__UID__); Database.insert(r,AccessLevel.SYSTEM_MODE); r=t.newSObject(r.Id); if(m=='update') { r.put('Name','z'); Database.update(r,AccessLevel.USER_MODE); } else Database.delete(r,AccessLevel.USER_MODE); o.put(m+'-user-plain','ok'); } catch(Exception e) { o.put(m+'-user-plain',e.getTypeName()+'|'+e.getMessage()); }
   Database.rollback(sp);
  }
  try { Schema.SObjectType t=g.get('RtEv__e'); if(t==null) o.put('publish','absent'); else { Database.SaveResult r=EventBus.publish(t.newSObject()); o.put('publish',r.isSuccess()?'ok':r.getErrors()[0].getStatusCode()+'|'+r.getErrors()[0].getMessage()); } } catch(Exception e) { o.put('publish',e.getTypeName()+'|'+e.getMessage()); }
  try { Database.query('SELECT Id,Val__c FROM RtSet__c LIMIT 1',AccessLevel.USER_MODE); o.put('user-setting','ok'); } catch(Exception e) { o.put('user-setting',e.getTypeName()+'|'+e.getMessage()); }
  String z=''; for(String k:o.keySet()) z+=k+'='+o.get(k)+'~~'; System.assert(false,'RT|'+z);
