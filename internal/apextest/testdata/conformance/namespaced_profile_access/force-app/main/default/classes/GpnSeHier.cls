@IsTest private class GpnSeHier {
 @IsTest static void h00() { String s=GpnSeUtil.setting('GpnSeBare',null,true); System.assert(false,s); }
 @IsTest static void h01() { String s=GpnSeUtil.setting('GpnSeOff',null,true); System.assert(false,s); }
 @IsTest static void h02() { String s=GpnSeUtil.setting('GpnSeSet',null,true); System.assert(false,s); }
 @IsTest static void h03() { String s=GpnSeUtil.setting('GpnSpBare',null,true); System.assert(false,s); }
 @IsTest static void h04() { String s=GpnSeUtil.setting('GpnSpSet',null,true); System.assert(false,s); }
 @IsTest static void h05() { String s=GpnSeUtil.setting('GpnSeBare','GpnPsNone',true); System.assert(false,s); }
 @IsTest static void h06() { String s=GpnSeUtil.setting('GpnSeBare','GpnPsSet',true); System.assert(false,s); }
 @IsTest static void h07() { String s=GpnSeUtil.setting('GpnSpBare','GpnPsSet',true); System.assert(false,s); }
 @IsTest static void h08() { String s=GpnSeUtil.setting('Standard User',null,true); System.assert(false,s); }
 @IsTest static void h09() { String s=GpnSeUtil.setting('Standard User','GpnPsSet',true); System.assert(false,s); }
 @IsTest static void h10() { String s=GpnSeUtil.setting('Standard Platform User',null,true); System.assert(false,s); }
 @IsTest static void h11() { String s=GpnSeUtil.setting('Standard Platform User','GpnPsSet',true); System.assert(false,s); }
 @IsTest static void h12() { String s=GpnSeUtil.setting('Marketing User',null,true); System.assert(false,s); }
 @IsTest static void h13() { String s=GpnSeUtil.setting('Marketing User','GpnPsSet',true); System.assert(false,s); }
 @IsTest static void h14() { String s=GpnSeUtil.setting('Minimum Access - Salesforce',null,true); System.assert(false,s); }
 @IsTest static void h15() { String s=GpnSeUtil.setting('Minimum Access - Salesforce','GpnPsSet',true); System.assert(false,s); }
 @IsTest static void h16() { String s=GpnSeUtil.setting('System Administrator',null,true); System.assert(false,s); }
}
