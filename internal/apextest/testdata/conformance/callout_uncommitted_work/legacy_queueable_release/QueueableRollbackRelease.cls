public class QueueableRollbackRelease implements Queueable, Database.AllowsCallouts {
      public void execute(QueueableContext context) {
        Savepoint point = Database.setSavepoint();
        insert new Account(Name='pending work');
        Database.rollback(point);
        Database.releaseSavepoint(point);
        HttpRequest request = new HttpRequest();
        request.setEndpoint('https://native.invalid');
        request.setMethod('GET');
        Integer status = new Http().send(request).getStatusCode();
        insert new Account(Name='probe-' + status);
      }
    }