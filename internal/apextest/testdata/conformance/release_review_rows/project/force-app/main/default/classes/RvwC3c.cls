@IsTest
public class RvwC3c {
    @IsTest static void run() {
        List<Account> a = new List<Account>{ new Account() };
        List<SObject> b = a;
        String r = 'ok';
        try { b.add(new Contact()); }
        catch (Exception e) { r = 'ex ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'OBS ' + r + ' size=' + a.size() + ' content=' + String.valueOf(a));
    }
}
