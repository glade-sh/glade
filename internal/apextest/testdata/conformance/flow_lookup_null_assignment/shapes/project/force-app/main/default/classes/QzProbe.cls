public class QzProbe {
 public static Map<String,String> trig=new Map<String,String>();
 static String show(Object value) {
  if(value==null) return 'NULL';
  if(value instanceof SObject) return 'record';
  return String.valueOf(value);
 }
 public static String dyn(String flowName, Map<String,Object> inputs, String output) {
  try {
   Flow.Interview interview=Flow.Interview.createInterview(flowName,inputs);
   interview.start();
   return show(interview.getVariableValue(output));
  } catch(Exception e) { return 'EX:'+e.getTypeName(); }
 }
 public static String typed(Map<String,Object> inputs) {
  try {
   Flow.Interview.QzOutV62 interview=new Flow.Interview.QzOutV62(inputs);
   interview.start();
   return show(interview.getVariableValue('outRec'));
  } catch(Exception e) { return 'EX:'+e.getTypeName(); }
 }
 public static String inv(String flowName, Map<String,Object> inputs, String output) {
  try {
   Invocable.Action action=Invocable.Action.createCustomAction('flow',flowName);
   for(String key:inputs.keySet()) action.setInvocationParameter(key,inputs.get(key));
   List<Invocable.Action.Result> results=action.invoke();
   if(!results[0].isSuccess()) return 'failed';
   return show(results[0].getOutputParameters().get(output));
  } catch(Exception e) { return 'EX:'+e.getTypeName(); }
 }
 public static String pair(String flowName, String seedId) {
  try {
   Invocable.Action action=Invocable.Action.createCustomAction('flow',flowName);
   action.setInvocationParameter('seedId',seedId);
   action.setInvocationParameter('clearValue',null);
   action.addInvocation();
   action.setInvocationParameter('seedId',seedId);
   action.setInvocationParameter('clearValue',new Account(Name='Qz given'));
   List<String> parts=new List<String>();
   for(Invocable.Action.Result result:action.invoke()) {
    parts.add(result.isSuccess()?show(result.getOutputParameters().get('outRec')):'failed');
   }
   return String.join(parts,',');
  } catch(Exception e) { return 'EX:'+e.getTypeName(); }
 }
 static void four(Map<String,String> o, String key, String flowName, Map<String,Object> nul, Map<String,Object> omit, String output) {
  o.put(key+'/dynnull',dyn(flowName,nul,output));
  o.put(key+'/dynomit',dyn(flowName,omit,output));
  o.put(key+'/invnull',inv(flowName,nul,output));
  o.put(key+'/invomit',inv(flowName,omit,output));
 }
 public static Map<String,String> observe() {
  Account seed=new Account(Name='Qz seed');insert seed;
  String s=String.valueOf(seed.Id);
  Map<String,Object> nul=new Map<String,Object>{'seedId'=>s,'clearValue'=>null};
  Map<String,Object> omit=new Map<String,Object>{'seedId'=>s};
  Map<String,String> o=new Map<String,String>();
  for(Integer v=50;v<=68;v++) four(o,'outv/'+v,'QzOutV'+v,nul,omit,'outRec');
  four(o,'intgt','QzInTgt',new Map<String,Object>{'tgt'=>new Account(Name='Qz given'),'clearValue'=>null},new Map<String,Object>{'tgt'=>new Account(Name='Qz given')},'tgt');
  four(o,'chain','QzChain',nul,omit,'outRec');
  o.put('none/dyn',dyn('QzNone',omit,'outRec'));
  o.put('none/inv',inv('QzNone',omit,'outRec'));
  o.put('typed/null',typed(nul));
  o.put('typed/omit',typed(omit));
  o.put('bulk/nullrecord',pair('QzOutV62',s));
  insert new Account(Name='Qz trig',Description=s);
  o.putAll(trig);
  four(o,'afterlit','QzAfterLit',nul,omit,'result');
  four(o,'aftercopy','QzAfterCopy',nul,omit,'outRec');
  four(o,'decname','QzDecName',nul,omit,'result');
  four(o,'beforedec','QzBeforeDec',nul,omit,'result');
  four(o,'beforeread','QzBeforeRead',nul,omit,'result');
  return o;
 }
}
