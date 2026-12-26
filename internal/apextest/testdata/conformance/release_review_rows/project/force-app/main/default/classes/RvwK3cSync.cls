@IsTest
public class RvwK3cSync {
    @IsTest static void run() {
        List<Integer> a = new List<Integer>{ 1 };
        List<Long> b = (List<Long>)(Object) a;
        String r;
        try { b.add(2L); r = 'ok a=' + a.size() + ' b=' + b.size(); }
        catch (Exception e) { r = 'ex ' + e.getTypeName() + ': ' + e.getMessage() + ' a=' + a.size() + ' b=' + b.size(); }
        System.assert(false, 'OBS sync ' + r);
    }
}
