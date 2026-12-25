public class HolSetTextAssigned {
    public static String run() { Set<String> texts = new Set<String>{ '001000000000009AAA' }; Set<Id> ids = texts; ids.add('001000000000008AAA'); return texts.size() + ' ' + ids.size(); }
}
