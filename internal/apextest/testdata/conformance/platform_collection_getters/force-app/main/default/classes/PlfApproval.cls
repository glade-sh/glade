public class PlfApproval {
    public static String run() { List<String> t = new List<String>(); Approval.ProcessSubmitRequest r = new Approval.ProcessSubmitRequest(); List<Id> ids = new List<Id>{ '005000000000001AAA' }; r.setNextApproverIds(ids); ids.add('005000000000002AAA'); t.add('setThenChanged=' + (r.getNextApproverIds().size())); r.getNextApproverIds().add('005000000000003AAA'); t.add('gotThenChanged=' + (r.getNextApproverIds().size())); return String.join(t, ' '); }
}
