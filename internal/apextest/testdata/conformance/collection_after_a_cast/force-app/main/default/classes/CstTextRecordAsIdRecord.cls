public class CstTextRecordAsIdRecord {
    public static String run() { Map<String, SObject> a = new Map<String, SObject>{ '001000000000001AAA' => new Account() }; Object o = a; Map<Id, SObject> b = (Map<Id, SObject>) o; b.put('001000000000002AAA', new Account()); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
