@IsTest
public class RvwC2b {
    @IsTest static void run() {
        Object o = new Map<String, Account>();
        Map<String, Object> w = (Map<String, Object>) o;
        String r = 'ok';
        try { w.put('x', 'text'); }
        catch (Exception e) { r = 'ex ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'OBS ' + r + ' size=' + w.size() + ' content=' + String.valueOf(w));
    }
}
