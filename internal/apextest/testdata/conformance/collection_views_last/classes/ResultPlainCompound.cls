@IsTest private class ResultPlainCompound {
    @IsTest static void inspectResult() {
        List<Decimal> a = new List<Decimal>{0};
        List<Decimal> d = a;
        String observed;
        try {
            Object x = d[0] += 1;
            observed = NumberFlags.inspect(x) + '|read=' + NumberFlags.inspect(d[0])
                + '|stored=' + NumberFlags.inspect(a[0]);
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed);
    }
}
