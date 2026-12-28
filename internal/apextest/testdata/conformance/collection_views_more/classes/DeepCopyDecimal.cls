@IsTest private class DeepCopyDecimal {
    @IsTest static void member() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        String observed;
        try {
            List<Decimal> dst=d.deepClone();
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
