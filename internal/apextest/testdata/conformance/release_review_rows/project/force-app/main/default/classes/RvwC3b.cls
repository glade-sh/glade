@IsTest
public class RvwC3b {
    @IsTest static void run() {
        List<Account> a = new List<Account>{ new Account() };
        List<SObject> b = a;
        String r = 'ok';
        try { b.set(0, new Contact()); }
        catch (Exception e) { r = 'ex ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'OBS ' + r + ' size=' + a.size() + ' content=' + String.valueOf(a));
    }
}
