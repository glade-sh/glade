public class HolMapIdAsText {
    public static String run() { Map<Id, String> ids = new Map<Id, String>{ '001000000000009AAA' => 'a' }; Object o = ids; Map<String, String> texts = (Map<String, String>) o; texts.put('001000000000008AAA', 'b'); return ids.size() + ' ' + texts.size(); }
}
