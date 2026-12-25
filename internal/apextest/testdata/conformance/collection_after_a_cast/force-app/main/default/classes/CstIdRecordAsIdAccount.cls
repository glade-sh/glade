public class CstIdRecordAsIdAccount {
    public static String run() { Map<Id, SObject> a = new Map<Id, SObject>{ '001000000000001AAA' => new Account(Name = 'a') }; Object o = a; Map<Id, Account> b = (Map<Id, Account>) o; b.put('001000000000002AAA', new Account(Name = 'b')); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
