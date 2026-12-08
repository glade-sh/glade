public class RL62Wrapper {
 public class Request {
  @InvocableVariable public List<Account> records;
  @InvocableVariable public String tag;
 }
 @InvocableMethod public static List<String> apply(List<Request> requests) {
  Request request=requests[0];
  List<String> names=new List<String>();
  if(request.records!=null) for(Account record: request.records) names.add(record==null?'null':record.Name);
  return new List<String>{requests.size()+'|'+(request.records==null?'null':String.join(names,','))+'|'+request.tag+'|'+((Object)request.records instanceof List<Account>)};
 }
}
