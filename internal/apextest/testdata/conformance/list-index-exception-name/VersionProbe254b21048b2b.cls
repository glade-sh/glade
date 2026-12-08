@IsTest private class VersionProbe254b21048b2b {
    @IsTest static void probe() {

String r;final List<Decimal> a=new List<Decimal>{1};--a[1];r=String.valueOf(a[1]);System.assert(false,'C126_RESULT|C166PF_114|'+JSON.serialize(new Map<String,Object>{'value'=>r}));
    }
}
