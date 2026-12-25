public class HolListTextAsIdWrong {
    public static String run() { List<String> texts = new List<String>{ '001000000000009AAA' }; Object o = texts; List<Id> ids = (List<Id>) o; texts.add('no id at all'); return texts.size() + ' ' + ids.size(); }
}
