@RestResource(urlMapping='/rtm67/*')
global without sharing class RtMore67 {
 public transient String got { get; set; }
 @HttpGet global static String go() {
  String job=RestContext.request.params.get('job'), tag=RestContext.request.params.get('tag');
  if(job=='queueable') { System.enqueueJob(new RtJob67(tag)); return 'queued'; }
  if(job=='batch') { Database.executeBatch(new RtJob67(tag)); return 'queued'; }
  if(job=='chain') { RtJob67 j=new RtJob67(tag); j.again=true; System.enqueueJob(j); return 'queued'; }
  if(job=='future') { RtJob67.later(tag); return 'queued'; }
  return all();
 }
 @HttpPost global static String post() { return all(); }
 @HttpPut global static String put() { return all(); }
 @HttpPatch global static String change() { return all(); }
 @HttpDelete global static String remove() { return all(); }
 public PageReference start() { enqueue('page'); got='GET'+all(); return null; }
 public PageReference act() { enqueue('postback'); got='ACT'+all(); return null; }
 private static void enqueue(String origin) {
  String tag=ApexPages.currentPage().getParameters().get('tag'); if(tag==null) return;
  System.enqueueJob(new RtJob67(tag+'|'+origin+'-queueable')); RtJob67.later(tag+'|'+origin+'-future');
 }
 public static String all() {
  Map<String,Object> a=new Map<String,Object>{'more'=>more()};
  for(String k:new List<String>{'Account','Contact','Case','Task','RtPlain__c'}) a.put(k,JSON.deserializeUntyped(RtProbe67.look(k)));
  return JSON.serialize(a);
 }
 public static Map<String,Object> more() {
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
  Map<String,SObject> made=new Map<String,SObject>{'plain'=>new RtPlain__c(Name='x'),'open'=>new RtPlain__c(Name='x',Open__c='y'),'note'=>new RtPlain__c(Name='x',Note__c='y'),'account'=>new Account(Name='x'),'setting'=>new RtSet__c(Name='x',Val__c='y')};
  for(String k:made.keySet()) {
   for(String m:new List<String>{'user','class'}) {
    Savepoint sp=Database.setSavepoint(); SObject r=made.get(k).clone(false,true);
    try { if(m=='user') Database.insert(r,AccessLevel.USER_MODE); else insert r; o.put('insert-'+m+'-'+k,'ok'); } catch(Exception e) { o.put('insert-'+m+'-'+k,e.getTypeName()+'|'+e.getMessage()); }
    Database.rollback(sp);
   }
  }
  for(String m:new List<String>{'update','delete'}) {
   Savepoint sp=Database.setSavepoint(); RtPlain__c r=new RtPlain__c(Name='x',OwnerId=UserInfo.getUserId());
   try { Database.insert(r,AccessLevel.SYSTEM_MODE); r=new RtPlain__c(Id=r.Id); if(m=='update') { r.Name='z'; Database.update(r,AccessLevel.USER_MODE); } else Database.delete(r,AccessLevel.USER_MODE); o.put(m+'-user-plain','ok'); } catch(Exception e) { o.put(m+'-user-plain',e.getTypeName()+'|'+e.getMessage()); }
   Database.rollback(sp);
  }
  for(String k:new List<String>{'plain','account','setting'}) {
   SObject r=k=='plain'?new RtPlain__c(Name='x',Open__c='y',Note__c='z'):(k=='account'?(SObject)new Account(Name='x',Fax='1',Phone='2'):new RtSet__c(Name='x',Val__c='y'));
   try { Map<String,Set<String>> gone=Security.stripInaccessible(AccessType.CREATABLE,new List<SObject>{r}).getRemovedFields(); String s=''; for(String n:gone.keySet()) { List<String> l=new List<String>(gone.get(n)); l.sort(); s+=n+':'+String.join(l,' ')+' '; } o.put('strip-'+k,s); } catch(Exception e) { o.put('strip-'+k,e.getTypeName()+'|'+e.getMessage()); }
  }
  try { Database.SaveResult r=EventBus.publish(new RtEv__e(Txt__c='x')); o.put('publish',r.isSuccess()?'ok':r.getErrors()[0].getStatusCode()+'|'+r.getErrors()[0].getMessage()); } catch(Exception e) { o.put('publish',e.getTypeName()+'|'+e.getMessage()); }
  try { List<RtSet__c> l=Database.query('SELECT Id,Val__c FROM RtSet__c LIMIT 1',AccessLevel.USER_MODE); o.put('user-setting','ok'); } catch(Exception e) { o.put('user-setting',e.getTypeName()+'|'+e.getMessage()); }
  try { RtSet__c l=RtSet__c.getInstance('x'); o.put('get-setting','ok'); } catch(Exception e) { o.put('get-setting',e.getTypeName()+'|'+e.getMessage()); }
  return o;
 }
}
