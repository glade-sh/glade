public class HolListIdPassed {
    public static String run() { List<Id> ids = new List<Id>{ '001000000000009AAA' }; take(ids); return '' + ids.size(); }
    static void take(List<String> given) { given.add('001000000000008AAA'); }
}
