public class FxProbe {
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
  Account seed=new Account(Name='Fx seed');insert seed;
  String s=String.valueOf(seed.Id);
  Map<String,Object> nul=new Map<String,Object>{'seedId'=>s,'clearValue'=>null};
  Map<String,Object> omit=new Map<String,Object>{'seedId'=>s};
  Map<String,String> o=new Map<String,String>();
  o.put('outrec/dynnull',dyn('FxOutRec',nul,'outRec'));
  o.put('outrec/dynomit',dyn('FxOutRec',omit,'outRec'));
  o.put('outrec/invnull',inv('FxOutRec',nul,'outRec'));
  o.put('outrec/invomit',inv('FxOutRec',omit,'outRec'));
  o.put('decide/dynomit',dyn('FxDecide',omit,'result'));
  o.put('decide/invnull',inv('FxDecide',nul,'result'));
  o.put('readfield/dynomit',dyn('FxReadField',omit,'result'));
  o.put('readfield/invnull',inv('FxReadField',nul,'result'));
  o.put('local/dyn',dyn('FxOutLocal',omit,'outRec'));
  o.put('local/inv',inv('FxOutLocal',omit,'outRec'));
  o.put('fresh/dynnull',dyn('FxOutFresh',nul,'outRec'));
  o.put('fresh/dynomit',dyn('FxOutFresh',omit,'outRec'));
  o.put('fresh/invnull',inv('FxOutFresh',nul,'outRec'));
  o.put('fresh/invomit',inv('FxOutFresh',omit,'outRec'));
  return o;
 }
}
