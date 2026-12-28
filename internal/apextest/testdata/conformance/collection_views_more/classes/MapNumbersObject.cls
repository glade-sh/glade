@IsTest private class MapNumbersObject {
    @IsTest static void viaValues() {
        Map<String,Decimal> nums=new Map<String,Integer>{'x'=>3};
        String observed;
        try {
            List<Object> dst=nums.values();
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
            Map<String,Object> m=new Map<String,Object>();
            m.putAll(nums);
            List<Object> dst=m.values();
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
            List<Object> dst=nums.clone().values();
            observed=NumberFlags.inspect(dst[0]);
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
