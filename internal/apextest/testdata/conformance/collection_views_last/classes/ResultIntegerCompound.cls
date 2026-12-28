@IsTest private class ResultIntegerCompound {
    @IsTest static void inspectResult() {
        List<Integer> a = new List<Integer>{0};
        List<Integer> d = a;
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
