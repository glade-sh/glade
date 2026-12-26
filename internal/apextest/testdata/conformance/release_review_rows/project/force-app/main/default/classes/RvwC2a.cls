@IsTest
public class RvwC2a {
    @IsTest static void run() {
        Object o = new Map<String, Account>();
        Map<String, Object> w = (Map<String, Object>) o;
        String r = 'ok';
        try { w.putAll(new Map<String, Object>{ 'x' => 'text' }); }
        catch (Exception e) { r = 'ex ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'OBS ' + r + ' size=' + w.size() + ' content=' + String.valueOf(w));
    }
}
