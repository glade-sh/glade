@IsTest private class GpnSeMdt {
 @IsTest static void m00() { String s=GpnSeUtil.mdt('GpnSeBare',null); System.assert(false,s); }
 @IsTest static void m01() { String s=GpnSeUtil.mdt('GpnSeMd',null); System.assert(false,s); }
 @IsTest static void m02() { String s=GpnSeUtil.mdt('GpnSpBare',null); System.assert(false,s); }
 @IsTest static void m03() { String s=GpnSeUtil.mdt('GpnSpMd',null); System.assert(false,s); }
 @IsTest static void m04() { String s=GpnSeUtil.mdt('GpnSeBare','GpnPsMd'); System.assert(false,s); }
 @IsTest static void m05() { String s=GpnSeUtil.mdt('GpnSpBare','GpnPsMd'); System.assert(false,s); }
 @IsTest static void m06() { String s=GpnSeUtil.mdt('Standard User',null); System.assert(false,s); }
 @IsTest static void m07() { String s=GpnSeUtil.mdt('Standard User','GpnPsMd'); System.assert(false,s); }
 @IsTest static void m08() { String s=GpnSeUtil.mdt('Standard Platform User',null); System.assert(false,s); }
 @IsTest static void m09() { String s=GpnSeUtil.mdt('Standard Platform User','GpnPsMd'); System.assert(false,s); }
 @IsTest static void m10() { String s=GpnSeUtil.mdt('Marketing User',null); System.assert(false,s); }
 @IsTest static void m11() { String s=GpnSeUtil.mdt('Marketing User','GpnPsMd'); System.assert(false,s); }
 @IsTest static void m12() { String s=GpnSeUtil.mdt('Minimum Access - Salesforce','GpnPsMd'); System.assert(false,s); }
 @IsTest static void m13() { String s=GpnSeUtil.mdt('System Administrator',null); System.assert(false,s); }
}
