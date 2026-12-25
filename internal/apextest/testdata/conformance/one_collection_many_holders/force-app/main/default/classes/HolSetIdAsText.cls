public class HolSetIdAsText {
    public static String run() { Set<Id> ids = new Set<Id>{ '001000000000009AAA' }; Object o = ids; Set<String> texts = (Set<String>) o; texts.add('001000000000008AAA'); return ids.size() + ' ' + texts.size() + ' ' + (o instanceof Set<String>) + ' ' + (o instanceof Set<Id>); }
}
