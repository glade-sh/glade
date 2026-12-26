@IsTest
public class RvwC1b {
    @IsTest static void run() {
        Map<Id, SObject> w = new Map<Id, Account>();
        String r = 'ok';
        try { w.putAll(new Map<Id, SObject>{ '001000000000001AAA' => new Contact(LastName = 'x') }); }
        catch (Exception e) { r = 'ex ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'OBS ' + r + ' size=' + w.size() + ' content=' + String.valueOf(w));
    }
}
