public class RL62Default {
 public static Integer constructions=0;
 public class Request {
  @InvocableVariable public List<Account> records=new List<Account>{new Account(Name='initializer')};
  @InvocableVariable public String tag='initializer';
  public String internalTag='internal';
  public Request() { RL62Default.constructions++; tag='constructor'; }
 }
 @InvocableMethod public static List<String> apply(List<Request> requests) {
  Request request=requests[0];
  String first=request.records==null?'null':request.records.isEmpty()?'empty':request.records[0].Name;
  return new List<String>{first+'|'+request.tag+'|'+request.internalTag+'|'+constructions};
 }
 public static String observe() {
  Map<String,Object> observations=new Map<String,Object>{'isTest'=>Test.isRunningTest()};
  for (String shape : new List<String>{'omittedRecords','omittedTag','explicitNull','allOmitted'}) {
   Invocable.Action action=Invocable.Action.createCustomAction('apex','RL62Default');
   if(shape=='omittedRecords' || shape=='explicitNull') action.setInvocationParameter('tag','provided');
   if(shape=='explicitNull') action.setInvocationParameter('records',null);
   if(shape=='omittedTag') action.setInvocationParameter('records',new List<Account>{new Account(Name='provided')});
   List<Invocable.Action.Result> rows=action.invoke();
   Map<String,Object> cell=new Map<String,Object>{'count'=>rows.size()};
   if(!rows.isEmpty()) {
    cell.put('success',rows[0].isSuccess());
    if(rows[0].isSuccess())cell.put('output',rows[0].getOutputParameters().get('output'));
   }
   observations.put(shape,cell);
  }
  return JSON.serialize(observations);
 }
}
