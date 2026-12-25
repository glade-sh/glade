public class CstIdAccountAsIdRecordWrong {
    public static String run() { Map<Id, Account> a = new Map<Id, Account>{ '001000000000001AAA' => new Account(Name = 'a') }; Object o = a; Map<Id, SObject> b = (Map<Id, SObject>) o; b.put('001000000000002AAA', new Contact()); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
