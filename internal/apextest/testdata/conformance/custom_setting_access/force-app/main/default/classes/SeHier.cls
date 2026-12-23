@IsTest private class SeHier {
 @IsTest static void h00() { String s=SeUtil.setting('SeBare',null,true); System.assert(false,s); }
 @IsTest static void h01() { String s=SeUtil.setting('SeOff',null,true); System.assert(false,s); }
 @IsTest static void h02() { String s=SeUtil.setting('SeSet',null,true); System.assert(false,s); }
 @IsTest static void h03() { String s=SeUtil.setting('SpBare',null,true); System.assert(false,s); }
 @IsTest static void h04() { String s=SeUtil.setting('SpSet',null,true); System.assert(false,s); }
 @IsTest static void h05() { String s=SeUtil.setting('SeBare','PsNone',true); System.assert(false,s); }
 @IsTest static void h06() { String s=SeUtil.setting('SeBare','PsSet',true); System.assert(false,s); }
 @IsTest static void h07() { String s=SeUtil.setting('SpBare','PsSet',true); System.assert(false,s); }
 @IsTest static void h08() { String s=SeUtil.setting('Standard User',null,true); System.assert(false,s); }
 @IsTest static void h09() { String s=SeUtil.setting('Standard User','PsSet',true); System.assert(false,s); }
 @IsTest static void h10() { String s=SeUtil.setting('Standard Platform User',null,true); System.assert(false,s); }
 @IsTest static void h11() { String s=SeUtil.setting('Standard Platform User','PsSet',true); System.assert(false,s); }
 @IsTest static void h12() { String s=SeUtil.setting('Marketing User',null,true); System.assert(false,s); }
 @IsTest static void h13() { String s=SeUtil.setting('Marketing User','PsSet',true); System.assert(false,s); }
 @IsTest static void h14() { String s=SeUtil.setting('Minimum Access - Salesforce',null,true); System.assert(false,s); }
 @IsTest static void h15() { String s=SeUtil.setting('Minimum Access - Salesforce','PsSet',true); System.assert(false,s); }
 @IsTest static void h16() { String s=SeUtil.setting('System Administrator',null,true); System.assert(false,s); }
}
