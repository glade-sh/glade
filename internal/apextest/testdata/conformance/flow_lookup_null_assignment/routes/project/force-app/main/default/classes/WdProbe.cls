public class WdProbe {
 static String run(Flow.Interview interview, String output) {
  interview.start();
  Object value=interview.getVariableValue(output);
  if(value instanceof SObject) return 'record';
  return String.valueOf(value);
 }
 public static String dyn(String flowName, Map<String,Object> inputs, String output) {
  try { return run(Flow.Interview.createInterview(flowName,inputs),output); } catch(Exception e) { return 'EX:'+e.getTypeName(); }
 }
 public static String inv(String flowName, Map<String,Object> inputs, String output) {
  try {
   Invocable.Action action=Invocable.Action.createCustomAction('flow',flowName);
   for(String key:inputs.keySet()) action.setInvocationParameter(key,inputs.get(key));
   List<Invocable.Action.Result> results=action.invoke();
   if(!results[0].isSuccess()) return 'failed';
   Object value=results[0].getOutputParameters().get(output);
   if(value instanceof SObject) return 'record';
   return String.valueOf(value);
  } catch(Exception e) { return 'EX:'+e.getTypeName(); }
 }
 public static Map<String,String> observe() {
  Account seed=new Account(Name='Wd seed');insert seed;
  String s=String.valueOf(seed.Id);
  Map<String,Object> nul=new Map<String,Object>{'seedId'=>s,'clearValue'=>null};
  Map<String,Object> omit=new Map<String,Object>{'seedId'=>s};
  Map<String,String> o=new Map<String,String>();
  for(Integer v=50;v<=68;v++) {
   String n='WdParentV'+v;
   o.put('flowapi/'+v+'/dynnull',dyn(n,nul,'result'));
   o.put('flowapi/'+v+'/invnull',inv(n,nul,'result'));
  }
  o.put('local/dyn',dyn('WdLocal',omit,'result'));
  o.put('local/inv',inv('WdLocal',omit,'result'));
  o.put('readfield/dynnull',dyn('WdReadField',nul,'result'));
  o.put('readfield/invomit',inv('WdReadField',omit,'result'));
  o.put('decide/dynnull',dyn('WdDecide',nul,'result'));
  o.put('decide/invomit',inv('WdDecide',omit,'result'));
  Map<String,Object> two=new Map<String,Object>{'seedId'=>s,'nullA'=>null,'nullB'=>null};
  o.put('two/dynnull',dyn('WdTwo',two,'result'));
  o.put('two/invnull',inv('WdTwo',two,'result'));
  o.put('two/invomit',inv('WdTwo',omit,'result'));
  o.put('outrec/dynnull',dyn('WdOutRec',nul,'outRec'));
  o.put('outrec/invnull',inv('WdOutRec',nul,'outRec'));
  o.put('outrec/invomit',inv('WdOutRec',omit,'outRec'));
  return o;
 }
}
