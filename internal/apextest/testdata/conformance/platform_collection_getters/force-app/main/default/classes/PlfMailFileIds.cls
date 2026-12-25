public class PlfMailFileIds {
    public static String run() { List<String> t = new List<String>(); Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); List<String> ids = new List<String>(); m.setEntityAttachments(ids); ids.add('001000000000001AAA'); t.add('setThenChanged=' + (m.getEntityAttachments().size())); m.getEntityAttachments().add('001000000000002AAA'); t.add('gotThenChanged=' + (m.getEntityAttachments().size())); t.add('given=' + (ids.size())); return String.join(t, ' '); }
}
