public class HolMapIdAssigned {
    public static String run() { Map<Id, String> ids = new Map<Id, String>{ '001000000000009AAA' => 'a' }; Map<String, String> texts = ids; texts.put('001000000000008AAA', 'b'); return ids.size() + ' ' + texts.size(); }
}
