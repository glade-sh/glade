public class RtQ49 implements Queueable {
  public void execute(QueueableContext c) {
    Boolean a = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').isAvailable();
    insert new Contact(LastName='qprobe', Title='q avail=' + a);
  }
}
