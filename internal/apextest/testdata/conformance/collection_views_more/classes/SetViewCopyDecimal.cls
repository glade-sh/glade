@IsTest private class SetViewCopyDecimal {
    @IsTest static void member() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        String observed;
        try {
            List<Decimal> dst=new List<Decimal>(new Set<Decimal>(d));
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
