public class HolListTextAsId {
    public static String run() { List<String> texts = new List<String>{ '001000000000009AAA' }; Object o = texts; List<Id> ids = (List<Id>) o; ids.add('001000000000008AAA'); return texts.size() + ' ' + ids.size(); }
}
