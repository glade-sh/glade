public class RL62Direct {
 @InvocableMethod public static List<String> apply(List<Account> records) {
  List<String> names=new List<String>();
  for(Account record: records) names.add(record==null?'null':record.Name);
  return new List<String>{records.size()+'|'+String.join(names,',')};
 }
}
