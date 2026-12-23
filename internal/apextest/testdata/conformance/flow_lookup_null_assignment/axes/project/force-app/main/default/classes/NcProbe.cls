public class NcProbe {
 public with sharing class Shared { public String run(Id seedId) { return NcProbe.dynamicNull('NcParentV61',seedId); } }
 public without sharing class Unshared { public String run(Id seedId) { return NcProbe.dynamicNull('NcParentV61',seedId); } }
 public inherited sharing class Inherited { public String run(Id seedId) { return NcProbe.dynamicNull('NcParentV61',seedId); } }
 public static String start(Flow.Interview interview) {
  interview.start();
  return (String)interview.getVariableValue('result');
 }
 public static String dynamicNull(String flowName, Id seedId) {
  return start(Flow.Interview.createInterview(flowName,new Map<String,Object>{'seedId'=>String.valueOf(seedId),'clearValue'=>null}));
 }
 public static String dynamicOmitted(String flowName, Id seedId) {
  return start(Flow.Interview.createInterview(flowName,new Map<String,Object>{'seedId'=>String.valueOf(seedId)}));
 }
 public static String invocable(String flowName, Id seedId) {
  Invocable.Action action=Invocable.Action.createCustomAction('flow',flowName);
  action.setInvocationParameter('seedId',String.valueOf(seedId));
  List<Invocable.Action.Result> results=action.invoke();
  return results[0].isSuccess() ? (String)results[0].getOutputParameters().get('result') : 'failed';
 }
 public static String looped(Id seedId, List<String> items) {
  return start(Flow.Interview.createInterview('NcLoop',new Map<String,Object>{'seedId'=>String.valueOf(seedId),'items'=>items,'clearValue'=>null}));
 }
 @future public static void later(Id seedId, Id contactId) {
  update new Contact(Id=contactId,Description=dynamicNull('NcParentV61',seedId));
 }
 public static String rows(Id seedId, Integer count, Boolean viaUpdate) {
  List<Contact> items=new List<Contact>();
  for(Integer i=0;i<count;i++) items.add(new Contact(LastName=viaUpdate ? 'Unrelated' : 'NcRow',AccountId=seedId));
  insert items;
  if(viaUpdate) { for(Contact item:items) item.LastName='NcRow'; update items; }
  List<String> seen=new List<String>();
  for(Contact item:[SELECT Description FROM Contact WHERE Id IN :items ORDER BY Id]) seen.add(item.Description);
  return String.join(seen,',');
 }
 public static Map<String,String> observe() {
  Account seed=new Account(Name='Nc seed');insert seed;
  Account gone=new Account(Name='Nc gone');insert gone;Id goneId=gone.Id;delete gone;
  Map<String,String> output=new Map<String,String>();
  for(String version:new List<String>{'50','54','58','61','64','66','68'}) {
   String flowName='NcParentV'+version;
   try { output.put('flowapi/'+version+'/null',dynamicNull(flowName,seed.Id)); } catch(Exception e) { output.put('flowapi/'+version+'/null','EX:'+e.getTypeName()); }
   try { output.put('flowapi/'+version+'/omitted',dynamicOmitted(flowName,seed.Id)); } catch(Exception e) { output.put('flowapi/'+version+'/omitted','EX:'+e.getTypeName()); }
   try { output.put('flowapi/'+version+'/invocable',invocable(flowName,seed.Id)); } catch(Exception e) { output.put('flowapi/'+version+'/invocable','EX:'+e.getTypeName()); }
   try { output.put('flowapi/'+version+'/nomatch',dynamicNull(flowName,goneId)); } catch(Exception e) { output.put('flowapi/'+version+'/nomatch','EX:'+e.getTypeName()); }
  }
  try { Account typed=null; output.put('static/typednull',start(new Flow.Interview.NcParentV61(new Map<String,Object>{'seedId'=>String.valueOf(seed.Id),'clearValue'=>typed}))); } catch(Exception e) { output.put('static/typednull','EX:'+e.getTypeName()); }
  try { output.put('static/omitted',start(new Flow.Interview.NcParentV61(new Map<String,Object>{'seedId'=>String.valueOf(seed.Id)}))); } catch(Exception e) { output.put('static/omitted','EX:'+e.getTypeName()); }
  try { output.put('loop/1',looped(seed.Id,new List<String>{'a'})); } catch(Exception e) { output.put('loop/1','EX:'+e.getTypeName()); }
  try { output.put('loop/2',looped(seed.Id,new List<String>{'a','b'})); } catch(Exception e) { output.put('loop/2','EX:'+e.getTypeName()); }
  try { output.put('loop/3',looped(seed.Id,new List<String>{'a','b','c'})); } catch(Exception e) { output.put('loop/3','EX:'+e.getTypeName()); }
  try { output.put('sharing/with',new Shared().run(seed.Id)); } catch(Exception e) { output.put('sharing/with','EX:'+e.getTypeName()); }
  try { output.put('sharing/without',new Unshared().run(seed.Id)); } catch(Exception e) { output.put('sharing/without','EX:'+e.getTypeName()); }
  try { output.put('sharing/inherited',new Inherited().run(seed.Id)); } catch(Exception e) { output.put('sharing/inherited','EX:'+e.getTypeName()); }
  for(Integer count:new List<Integer>{1,2,3}) {
   try { output.put('trigger/insert/'+count,rows(seed.Id,count,false)); } catch(Exception e) { output.put('trigger/insert/'+count,'EX:'+e.getTypeName()); }
   try { output.put('trigger/update/'+count,rows(seed.Id,count,true)); } catch(Exception e) { output.put('trigger/update/'+count,'EX:'+e.getTypeName()); }
  }
  return output;
 }
}
