public class CstMapAsSame {
    public static String run() { Map<Id, Account> a = new Map<Id, Account>{ '001000000000001AAA' => new Account(Name = 'a') }; Object o = a; Map<Id, Account> b = (Map<Id, Account>) o; b.put('001000000000002AAA', new Account()); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
