public class ObserveLoggedTask {
 public static String observe(Integer n) {
  Account parent = new Account(Name='Flow parent');
  insert parent;
  String s='é'.repeat(n);
  Flow.Interview.createInterview('ActivityEmailTrue',new Map<String,Object>{'Address'=>UserInfo.getUserEmail(),'Body'=>'Flow body','RelatedId'=>parent.Id,'Subject'=>s}).start();
  List<EmailMessage> messages = [SELECT ActivityId,Subject FROM EmailMessage WHERE RelatedToId=:parent.Id];
  List<Task> tasks=[SELECT Subject,Status,IsClosed FROM Task WHERE WhatId=:parent.Id];
  if(messages.size()!=1 || tasks.size()!=1) return 'counts '+messages.size()+'/'+tasks.size();
  Task t=tasks[0];
  return JSON.serialize(new List<Object>{messages[0].Subject==s,t.Subject,t.Status,t.IsClosed,messages[0].ActivityId==t.Id});
 }
}
