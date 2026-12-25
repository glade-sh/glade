public class HolSetIdAsTextWrong {
    public static String run() { Set<Id> ids = new Set<Id>{ '001000000000009AAA' }; Object o = ids; Set<String> texts = (Set<String>) o; texts.add('no id at all'); return ids.size() + ' ' + texts.size(); }
}
