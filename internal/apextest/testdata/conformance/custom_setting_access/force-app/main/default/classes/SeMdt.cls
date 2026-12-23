@IsTest private class SeMdt {
 @IsTest static void m00() { String s=SeUtil.mdt('SeBare',null); System.assert(false,s); }
 @IsTest static void m01() { String s=SeUtil.mdt('SeMd',null); System.assert(false,s); }
 @IsTest static void m02() { String s=SeUtil.mdt('SpBare',null); System.assert(false,s); }
 @IsTest static void m03() { String s=SeUtil.mdt('SpMd',null); System.assert(false,s); }
 @IsTest static void m04() { String s=SeUtil.mdt('SeBare','PsMd'); System.assert(false,s); }
 @IsTest static void m05() { String s=SeUtil.mdt('SpBare','PsMd'); System.assert(false,s); }
 @IsTest static void m06() { String s=SeUtil.mdt('Standard User',null); System.assert(false,s); }
 @IsTest static void m07() { String s=SeUtil.mdt('Standard User','PsMd'); System.assert(false,s); }
 @IsTest static void m08() { String s=SeUtil.mdt('Standard Platform User',null); System.assert(false,s); }
 @IsTest static void m09() { String s=SeUtil.mdt('Standard Platform User','PsMd'); System.assert(false,s); }
 @IsTest static void m10() { String s=SeUtil.mdt('Marketing User',null); System.assert(false,s); }
 @IsTest static void m11() { String s=SeUtil.mdt('Marketing User','PsMd'); System.assert(false,s); }
 @IsTest static void m12() { String s=SeUtil.mdt('Minimum Access - Salesforce','PsMd'); System.assert(false,s); }
 @IsTest static void m13() { String s=SeUtil.mdt('System Administrator',null); System.assert(false,s); }
}
