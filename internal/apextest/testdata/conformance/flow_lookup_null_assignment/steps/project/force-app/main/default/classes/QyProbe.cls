public class QyProbe {
 static String show(Object value) {
  if(value==null) return 'NULL';
  if(value instanceof SObject) return 'record';
  return String.valueOf(value);
 }
 static Map<String,Object> inputs(String seedId, Boolean explicitNull) {
  Map<String,Object> vals=new Map<String,Object>{'seedId'=>seedId};
  if(explicitNull) vals.put('clearValue',null);
  return vals;
 }
 public static String dyn(String flowName, Map<String,Object> vals, String output, Boolean text) {
  try {
   Flow.Interview interview=Flow.Interview.createInterview(flowName,vals);
   interview.start();
   return show(interview.getVariableValue(output));
  } catch(Exception e) { return text ? e.getMessage() : 'EX:'+e.getTypeName(); }
 }
 public static String inv(String flowName, Map<String,Object> vals, String output, Boolean text) {
  try {
   Invocable.Action action=Invocable.Action.createCustomAction('flow',flowName);
   for(String key:vals.keySet()) action.setInvocationParameter(key,vals.get(key));
   List<Invocable.Action.Result> results=action.invoke();
   if(!results[0].isSuccess()) {
    if(!text) return 'failed';
    List<String> parts=new List<String>();
    for(Invocable.Action.Error err:results[0].getErrors()) parts.add(err.getCode()+'|'+err.getMessage());
    return String.join(parts,'||');
   }
   return show(results[0].getOutputParameters().get(output));
  } catch(Exception e) { return text ? e.getMessage() : 'EX:'+e.getTypeName(); }
 }
 static String typed(String family, Map<String,Object> vals, String output) {
  try {
   Flow.Interview interview;
   if(family=='QyCopy') interview=new Flow.Interview.QyCopyV62(vals);
   else if(family=='QyLit') interview=new Flow.Interview.QyLitV62(vals);
   else if(family=='QyDecName') interview=new Flow.Interview.QyDecNameV62(vals);
   else if(family=='QyBefDec') interview=new Flow.Interview.QyBefDecV62(vals);
   else interview=new Flow.Interview.QyBefReadV62(vals);
   interview.start();
   return show(interview.getVariableValue(output));
  } catch(Exception e) { return 'EX:'+e.getTypeName(); }
 }
 static String span(String family, String route, String output, String seedId) {
  Map<String,List<String>> byValue=new Map<String,List<String>>();
  List<String> seen=new List<String>();
  for(Integer v=50;v<=68;v++) {
   Map<String,Object> vals=inputs(seedId,route.endsWith('null'));
   String value=route.startsWith('dyn') ? dyn(family+'V'+v,vals,output,false) : inv(family+'V'+v,vals,output,false);
   if(!byValue.containsKey(value)) { byValue.put(value,new List<String>()); seen.add(value); }
   byValue.get(value).add(String.valueOf(v));
  }
  List<String> parts=new List<String>();
  for(String value:seen) parts.add(value+'@'+String.join(byValue.get(value),','));
  return String.join(parts,';');
 }
 public static Map<String,String> family(String fam, String output) {
  Account seed=new Account(Name='Qy seed');insert seed;
  String s=String.valueOf(seed.Id);
  Map<String,String> o=new Map<String,String>();
  for(String route:new List<String>{'dynnull','dynomit','invnull','invomit'}) o.put(route,span(fam,route,output,s));
  o.put('typed/null',typed(fam,inputs(s,true),output));
  o.put('typed/omit',typed(fam,inputs(s,false),output));
  return o;
 }
 public static Map<String,String> texts() {
  Account seed=new Account(Name='Qy seed');insert seed;
  String s=String.valueOf(seed.Id);
  Map<String,String> o=new Map<String,String>();
  o.put('befread/dynnull',dyn('QyBefReadV62',inputs(s,true),'result',true));
  o.put('befdec/dynnull',dyn('QyBefDecV62',inputs(s,true),'result',true));
  o.put('decname/dynomit',dyn('QyDecNameV62',inputs(s,false),'result',true));
  o.put('befread/invnull',inv('QyBefReadV62',inputs(s,true),'result',true));
  o.put('befdec/invnull',inv('QyBefDecV62',inputs(s,true),'result',true));
  o.put('decname/invnull',inv('QyDecNameV62',inputs(s,true),'result',true));
  for(String key:o.keySet()) o.put(key,o.get(key).replace(s,'SEEDID').left(450));
  return o;
 }
}
