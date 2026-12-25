public class CstIdAccountAsTextAccount {
    public static String run() { Map<Id, Account> a = new Map<Id, Account>{ '001000000000001AAA' => new Account(Name = 'a') }; Object o = a; Map<String, Account> b = (Map<String, Account>) o; b.put('001000000000002AAA', new Account(Name = 'b')); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
