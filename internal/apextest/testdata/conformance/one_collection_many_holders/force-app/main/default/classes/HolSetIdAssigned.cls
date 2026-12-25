public class HolSetIdAssigned {
    public static String run() { Set<Id> ids = new Set<Id>{ '001000000000009AAA' }; Set<String> texts = ids; texts.add('001000000000008AAA'); return ids.size() + ' ' + texts.size(); }
}
