@IsTest
public class RvwD1b {
    @IsTest static void run() {
        RvwEq.xs.add(new RvwEq());
        RvwEq.xs.add(new RvwEq());
        List<RvwEq> ys = new List<RvwEq>{ new RvwEq(), new RvwEq() };
        String r;
        try { Boolean q = ys == RvwEq.xs; r = 'result=' + q; }
        catch (Exception e) { r = 'ex ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'OBS ' + r + ' xs=' + RvwEq.xs.size() + ' ys=' + ys.size());
    }
}
