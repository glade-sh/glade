public class CstPutIdRecord {
    public static String run() { Map<Id, Account> a = new Map<Id, Account>{ '001000000000001AAA' => new Account(Name = 'a') }; Map<Id, SObject> b = a; b.put('001000000000002AAA', new Account()); return a.size() + ' ' + b.size(); }
}
