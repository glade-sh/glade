public class HolSetTextAsId {
    public static String run() { Set<String> texts = new Set<String>{ '001000000000009AAA' }; Object o = texts; Set<Id> ids = (Set<Id>) o; ids.add('001000000000008AAA'); return texts.size() + ' ' + ids.size(); }
}
