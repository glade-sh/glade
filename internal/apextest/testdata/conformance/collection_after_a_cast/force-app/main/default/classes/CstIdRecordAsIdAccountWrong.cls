public class CstIdRecordAsIdAccountWrong {
    public static String run() { Map<Id, SObject> a = new Map<Id, SObject>{ '001000000000001AAA' => new Contact() }; Object o = a; Map<Id, Account> b = (Map<Id, Account>) o;  return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
