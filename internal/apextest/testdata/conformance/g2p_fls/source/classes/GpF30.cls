@IsTest private class GpF30 {
  public class Job implements Queueable { public void execute(QueueableContext c) { String s; try { insert new Account(Name = 'gp', Gp_Secret__c = 'x'); s = 'ok'; } catch (Exception e) { s = Gp.ex(e); } insert new Gp_Log__c(Name = 'r', Note__c = s.left(250)); } }
  @IsTest static void probe() {
    User u = Gp.mk('Standard User', new List<String>(), null);
    System.runAs(u) { Test.startTest(); System.enqueueJob(new Job()); Test.stopTest(); }
    String s = 'none'; for (Gp_Log__c l : [SELECT Note__c FROM Gp_Log__c]) { s = l.Note__c; }
    Gp.fin(s);
  }
}
