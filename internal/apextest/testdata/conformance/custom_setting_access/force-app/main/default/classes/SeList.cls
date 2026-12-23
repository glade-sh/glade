@IsTest private class SeList {
 @IsTest static void l00() { String s=SeUtil.setting('SeBare',null,false); System.assert(false,s); }
 @IsTest static void l01() { String s=SeUtil.setting('SeOff',null,false); System.assert(false,s); }
 @IsTest static void l02() { String s=SeUtil.setting('SeSet',null,false); System.assert(false,s); }
 @IsTest static void l03() { String s=SeUtil.setting('SpBare',null,false); System.assert(false,s); }
 @IsTest static void l04() { String s=SeUtil.setting('SpSet',null,false); System.assert(false,s); }
 @IsTest static void l05() { String s=SeUtil.setting('SeBare','PsNone',false); System.assert(false,s); }
 @IsTest static void l06() { String s=SeUtil.setting('SeBare','PsSet',false); System.assert(false,s); }
 @IsTest static void l07() { String s=SeUtil.setting('SpBare','PsSet',false); System.assert(false,s); }
 @IsTest static void l08() { String s=SeUtil.setting('Standard User',null,false); System.assert(false,s); }
 @IsTest static void l09() { String s=SeUtil.setting('Standard User','PsSet',false); System.assert(false,s); }
 @IsTest static void l10() { String s=SeUtil.setting('Standard Platform User',null,false); System.assert(false,s); }
 @IsTest static void l11() { String s=SeUtil.setting('Standard Platform User','PsSet',false); System.assert(false,s); }
 @IsTest static void l12() { String s=SeUtil.setting('Marketing User',null,false); System.assert(false,s); }
 @IsTest static void l13() { String s=SeUtil.setting('Marketing User','PsSet',false); System.assert(false,s); }
 @IsTest static void l14() { String s=SeUtil.setting('Minimum Access - Salesforce',null,false); System.assert(false,s); }
 @IsTest static void l15() { String s=SeUtil.setting('Minimum Access - Salesforce','PsSet',false); System.assert(false,s); }
 @IsTest static void l16() { String s=SeUtil.setting('System Administrator',null,false); System.assert(false,s); }
}
