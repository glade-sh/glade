@IsTest
private class Rank61T {
    @IsTest
    static void counted() {
        Base61 b = new Loft61();
        String s = b.asked() + ',' + b.asked() + ',' + b.asked();
        b.more();
        System.assert(false, 'ROWS\nresult: ' + s + ' ' + Base61.rank + ' ' + ((Loft61) b).rank);
    }
}
