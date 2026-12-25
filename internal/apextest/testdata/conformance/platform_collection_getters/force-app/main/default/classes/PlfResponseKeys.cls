public class PlfResponseKeys {
    public static String run() { List<String> t = new List<String>(); HttpResponse r = new HttpResponse(); r.setHeader('A', '1'); List<String> k = r.getHeaderKeys(); r.setHeader('B', '1'); t.add('takenBeforeSet=' + (k.size())); try { k.add('c'); t.add('added=' + r.getHeaderKeys().size()); } catch (Exception e) { t.add('add=' + e.getTypeName() + ' ' + e.getMessage()); } return String.join(t, ' '); }
}
