@IsTest private class CopyControls {
    @IsTest static void integerMember() {
        List<Integer> src=new List<Integer>{3};
        String observed;
        try {
            List<Object> dst=new List<Object>();
            dst.addAll(src);
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void decimalMember() {
        List<Decimal> src=new List<Decimal>{3.0};
        String observed;
        try {
            List<Object> dst=new List<Object>();
            dst.addAll(src);
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
