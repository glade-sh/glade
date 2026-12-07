public class RL62Probe {
 public static String observe() {
  Map<String,Object> observations=new Map<String,Object>{'isTest'=>Test.isRunningTest()};
  List<Account> accounts=new List<Account>{new Account(Name='a'),new Account(Name='b')};
  List<SObject> genericRecords=new List<SObject>{accounts[0],accounts[1]};
  List<SObject> queried;
  insert accounts;
  queried=Database.query('SELECT Name FROM Account WHERE Id IN :accounts ORDER BY Name');
  for (String shape : new List<String>{'typed','generic','queried','empty','null','scalar','wrong','mixed','nullItem','typedTag','genericTag','omitted','directTyped','directGeneric','directScalar'}) {
   Map<String,Object> cell=new Map<String,Object>();
   observations.put(shape,cell);
   try {
    Invocable.Action action=Invocable.Action.createCustomAction('apex',shape.startsWith('direct')?'RL62Direct':'RL62Wrapper');
    if(shape=='typed' || shape=='typedTag' || shape=='directTyped')action.setInvocationParameter('records',accounts);
    if(shape=='generic' || shape=='genericTag' || shape=='directGeneric')action.setInvocationParameter('records',genericRecords);
    if(shape=='queried')action.setInvocationParameter('records',queried);
    if(shape=='empty')action.setInvocationParameter('records',new List<SObject>());
    if(shape=='null')action.setInvocationParameter('records',null);
    if(shape=='scalar' || shape=='directScalar')action.setInvocationParameter('records',accounts[0]);
    if(shape=='wrong')action.setInvocationParameter('records',new List<Contact>{new Contact(LastName='wrong')});
    if(shape=='mixed')action.setInvocationParameter('records',new List<SObject>{accounts[0],new Contact(LastName='wrong')});
    if(shape=='nullItem')action.setInvocationParameter('records',new List<SObject>{accounts[0],null});
    if(shape.endsWith('Tag') || shape=='omitted')action.setInvocationParameter('tag','tagged');
    List<Invocable.Action.Result> rows=action.invoke();
    cell.put('count',rows.size());
    cell.put('success',rows[0].isSuccess());
    if(rows[0].isSuccess()) cell.put('output',rows[0].getOutputParameters().get('output'));
    else cell.put('error',rows[0].getErrors()[0].getMessage());
   } catch(Exception e) {cell.put('exception',e.getTypeName());cell.put('error',e.getMessage());}
  }
  delete accounts;
  return JSON.serialize(observations);
 }
}
