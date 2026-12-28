@IsTest private class MapNumbersDecimal {
    @IsTest static void viaValues() {
        Map<String,Decimal> nums=new Map<String,Integer>{'x'=>3};
        String observed;
        try {
            List<Decimal> dst=nums.values();
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void viaCopy() {
        Map<String,Decimal> nums=new Map<String,Integer>{'x'=>3};
        String observed;
        try {
            List<Decimal> dst=new Map<String,Decimal>(nums).values();
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void viaPutAll() {
        Map<String,Decimal> nums=new Map<String,Integer>{'x'=>3};
        String observed;
        try {
            Map<String,Decimal> m=new Map<String,Decimal>();
            m.putAll(nums);
            List<Decimal> dst=m.values();
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void viaClone() {
        Map<String,Decimal> nums=new Map<String,Integer>{'x'=>3};
        String observed;
        try {
            List<Decimal> dst=nums.clone().values();
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
