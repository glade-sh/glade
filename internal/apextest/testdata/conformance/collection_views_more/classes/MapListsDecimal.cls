@IsTest private class MapListsDecimal {
    @IsTest static void viaCopy() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        String observed;
        try {
            Map<String,List<Decimal>> m=new Map<String,List<Decimal>>{'x'=>d};
            Map<String,List<Decimal>> copied=new Map<String,List<Decimal>>(m);
            List<Decimal> dst=copied.values()[0];
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void viaClone() {
        List<Integer> src=new List<Integer>{3};
        List<Decimal> d=src;
        String observed;
        try {
            Map<String,List<Decimal>> m=new Map<String,List<Decimal>>{'x'=>d};
            Map<String,List<Decimal>> copied=m.clone();
            List<Decimal> dst=copied.values()[0];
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
            Map<String,List<Decimal>> m=new Map<String,List<Decimal>>{'x'=>d};
            Map<String,List<Decimal>> copied=new Map<String,List<Decimal>>();
            copied.putAll(m);
            List<Decimal> dst=copied.values()[0];
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
