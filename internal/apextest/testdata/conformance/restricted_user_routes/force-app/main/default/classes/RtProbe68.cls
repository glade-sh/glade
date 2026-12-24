@RestResource(urlMapping='/rt68/*')
global without sharing class RtProbe68 {
 @HttpGet global static String go() {
  String kind=RestContext.request.params.get('kind');
  if(RestContext.request.params.get('vf')!=null) { PageReference p=new PageReference('/apex/RtPage68'); p.getParameters().put('kind',kind); return p.getContent().toString(); }
  return look(kind);
 }
 public String getAll() { return look(ApexPages.currentPage().getParameters().get('kind')); }
 public static String look(String kind) {
  Map<String,Object> o=new Map<String,Object>();
  Schema.DescribeSObjectResult d=Schema.getGlobalDescribe().get(kind).getDescribe();
  String s=''; for(Boolean b:new List<Boolean>{d.isAccessible(),d.isCreateable(),d.isUpdateable(),d.isDeletable(),d.isQueryable()}) s+=b?'1':'0';
  o.put('d',s);
  List<String> f=new List<String>(); Map<String,Schema.SObjectField> m=d.fields.getMap(); List<String> names=new List<String>(m.keySet()); names.sort();
  for(String n:names){ Schema.DescribeFieldResult g=m.get(n).getDescribe(); f.add(g.getName()+':'+(g.isAccessible()?'1':'0')+(g.isCreateable()?'1':'0')+(g.isUpdateable()?'1':'0')); }
  o.put('f',String.join(f,','));
  String more=kind=='Account'?',Phone':(kind=='RtPlain__c'?',Note__c':''); String open=kind=='RtPlain__c'?',Open__c':(kind=='Account'?',Fax':'');
  for(String q:new List<String>{'SELECT Id FROM '+kind+' LIMIT 1','SELECT Id'+more+' FROM '+kind+' LIMIT 1','SELECT Id'+open+' FROM '+kind+' LIMIT 1'}) {
   String k=q.contains(',Open')||q.contains(',Fax')?'x':(q.contains(',')?'g':'i');
   if(o.containsKey('sys-'+k)) continue;
   try { Database.query(q); o.put('sys-'+k,'ok'); } catch(Exception e) { o.put('sys-'+k,e.getTypeName()+'|'+e.getMessage()); }
   try { Database.query(q,AccessLevel.USER_MODE); o.put('user-'+k,'ok'); } catch(Exception e) { o.put('user-'+k,e.getTypeName()+'|'+e.getMessage()); }
   try { Database.query(q.replace(' LIMIT',' WITH SECURITY_ENFORCED LIMIT')); o.put('se-'+k,'ok'); } catch(Exception e) { o.put('se-'+k,e.getTypeName()+'|'+e.getMessage()); }
  }
  try { o.put('perm',FeatureManagement.checkPermission('RtCustom')?'true':'false'); } catch(Exception e) { o.put('perm',e.getTypeName()+'|'+e.getMessage()); }
  return JSON.serialize(o);
 }
}
