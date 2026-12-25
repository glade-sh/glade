public class HolSetIdPassed {
    public static String run() { Set<Id> ids = new Set<Id>{ '001000000000009AAA' }; take(ids); return '' + ids.size(); }
    static void take(Set<String> given) { given.add('001000000000008AAA'); }
}
