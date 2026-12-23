public class MaName {
  static void run(Account a) {
    Approval.ProcessSubmitRequest q = new Approval.ProcessSubmitRequest();
    q.setObjectId(a.Id);
    Approval.ProcessResult r = Approval.process(q);
    Approval.LockResult l = Approval.lock(a.Id);
    Boolean ok = l.isSuccess();
    String s = Site.getName();
    Id n = Network.getNetworkId();
    Approval x;
  }
}
