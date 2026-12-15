@IsTest private class GpE20 {
  static void log(String s) { insert new Gp_Log__c(Name = 'r', Note__c = s.left(250)); }
  public class Job implements Queueable { Id gid; public Job(Id g) { gid = g; } public void execute(QueueableContext c) { Contact good = [SELECT Id, Email FROM Contact WHERE Id = :gid]; String s; try { EmailMessage m = new EmailMessage(Subject = 'gp', ToAddress = good.Email, ToIds = new String[]{String.valueOf(good.Id)}, Status = '3', FromAddress = 'from@example.invalid'); insert m; s = 'ok'; } catch (Exception e) { s = Gp.ex(e); } GpE20.log(s); } }
  @IsTest static void probe() {
    Contact good = new Contact(LastName = 'Gp', Email = 'gp-good@example.invalid'); insert good;
    Test.startTest(); System.enqueueJob(new Job(good.Id)); Test.stopTest();
    String s = 'none'; for (Gp_Log__c l : [SELECT Note__c FROM Gp_Log__c]) { s = l.Note__c; }
    Gp.fin(s);
  }
}
