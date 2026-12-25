public class HolListIdAsText {
    public static String run() { List<Id> ids = new List<Id>{ '001000000000009AAA' }; Object o = ids; List<String> texts = (List<String>) o; texts.add('001000000000008AAA'); return ids.size() + ' ' + texts.size() + ' ' + (o instanceof List<String>) + ' ' + (o instanceof List<Id>); }
}
