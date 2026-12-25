public class HolListTextAssigned {
    public static String run() { List<String> texts = new List<String>{ '001000000000009AAA' }; List<Id> ids = texts; ids.add('001000000000008AAA'); return texts.size() + ' ' + ids.size(); }
}
