public class PlfInbound {
    public static String run() { List<String> t = new List<String>(); Messaging.InboundEmail m = new Messaging.InboundEmail(); List<String> to = new List<String>{ 'a' }; m.toAddresses = to; to.add('b'); t.add('given=' + (m.toAddresses.size())); t.add('same=' + (m.toAddresses === to)); return String.join(t, ' '); }
}
