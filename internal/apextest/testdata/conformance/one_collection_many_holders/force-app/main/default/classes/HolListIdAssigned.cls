public class HolListIdAssigned {
    public static String run() { List<Id> ids = new List<Id>{ '001000000000009AAA' }; List<String> texts = ids; texts.add('001000000000008AAA'); return ids.size() + ' ' + texts.size(); }
}
