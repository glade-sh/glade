public class HolListIdAsTextWrong {
    public static String run() { List<Id> ids = new List<Id>{ '001000000000009AAA' }; Object o = ids; List<String> texts = (List<String>) o; texts.add('no id at all'); return ids.size() + ' ' + texts.size(); }
}
