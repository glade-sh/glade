@IsTest private class GpnSeList {
 @IsTest static void l00() { String s=GpnSeUtil.setting('GpnSeBare',null,false); System.assert(false,s); }
 @IsTest static void l01() { String s=GpnSeUtil.setting('GpnSeOff',null,false); System.assert(false,s); }
 @IsTest static void l02() { String s=GpnSeUtil.setting('GpnSeSet',null,false); System.assert(false,s); }
 @IsTest static void l03() { String s=GpnSeUtil.setting('GpnSpBare',null,false); System.assert(false,s); }
 @IsTest static void l04() { String s=GpnSeUtil.setting('GpnSpSet',null,false); System.assert(false,s); }
 @IsTest static void l05() { String s=GpnSeUtil.setting('GpnSeBare','GpnPsNone',false); System.assert(false,s); }
 @IsTest static void l06() { String s=GpnSeUtil.setting('GpnSeBare','GpnPsSet',false); System.assert(false,s); }
 @IsTest static void l07() { String s=GpnSeUtil.setting('GpnSpBare','GpnPsSet',false); System.assert(false,s); }
 @IsTest static void l08() { String s=GpnSeUtil.setting('Standard User',null,false); System.assert(false,s); }
 @IsTest static void l09() { String s=GpnSeUtil.setting('Standard User','GpnPsSet',false); System.assert(false,s); }
 @IsTest static void l10() { String s=GpnSeUtil.setting('Standard Platform User',null,false); System.assert(false,s); }
 @IsTest static void l11() { String s=GpnSeUtil.setting('Standard Platform User','GpnPsSet',false); System.assert(false,s); }
 @IsTest static void l12() { String s=GpnSeUtil.setting('Marketing User',null,false); System.assert(false,s); }
 @IsTest static void l13() { String s=GpnSeUtil.setting('Marketing User','GpnPsSet',false); System.assert(false,s); }
 @IsTest static void l14() { String s=GpnSeUtil.setting('Minimum Access - Salesforce',null,false); System.assert(false,s); }
 @IsTest static void l15() { String s=GpnSeUtil.setting('Minimum Access - Salesforce','GpnPsSet',false); System.assert(false,s); }
 @IsTest static void l16() { String s=GpnSeUtil.setting('System Administrator',null,false); System.assert(false,s); }
}
