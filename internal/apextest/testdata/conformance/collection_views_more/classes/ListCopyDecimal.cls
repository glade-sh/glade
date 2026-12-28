@IsTest private class ListCopyDecimal {
    @IsTest static void control() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        String observed;
        try {
            List<Decimal> dst=new List<Decimal>();
            dst.add(d[0]);
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void viaBulk() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        String observed;
        try {
            List<Decimal> dst=new List<Decimal>();
            dst.addAll(d);
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void copy() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        String observed;
        try {
            List<Decimal> dst=new List<Decimal>(d);
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void cloned() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        String observed;
        try {
            List<Decimal> dst=d.clone();
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void setCopy() {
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
    @IsTest static void nestedValues() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        String observed;
        try {
            List<Decimal> dst=new Map<String,List<Decimal>>{'x'=>d}.values()[0];
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
