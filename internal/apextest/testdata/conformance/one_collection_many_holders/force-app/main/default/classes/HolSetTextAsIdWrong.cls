public class HolSetTextAsIdWrong {
    public static String run() { Set<String> texts = new Set<String>{ '001000000000009AAA' }; Object o = texts; Set<Id> ids = (Set<Id>) o; texts.add('no id at all'); return texts.size() + ' ' + ids.size(); }
}
