@IsTest private class PfObj {
 static void go(String p,Boolean m){ String s=PfUtil.objects(p,m); System.assert(false,'OBJ|'+p+(m?' +mk':'')+'|'+s); }
 @IsTest static void p00() { go('System Administrator',false); }
 @IsTest static void p01() { go('Standard User',false); }
 @IsTest static void p02() { go('Marketing User',false); }
 @IsTest static void p03() { go('Contract Manager',false); }
 @IsTest static void p04() { go('Solution Manager',false); }
 @IsTest static void p05() { go('Read Only',false); }
 @IsTest static void p06() { go('Standard Platform User',false); }
 @IsTest static void p07() { go('Minimum Access - Salesforce',false); }
 @IsTest static void p08() { go('Minimum Access - API Only Integrations',false); }
 @IsTest static void p09() { go('Force.com - App Subscription User',false); }
 @IsTest static void p10() { go('Force.com - Free User',false); }
 @IsTest static void p11() { go('Partner App Subscription User',false); }
 @IsTest static void p12() { go('Company Communities User',false); }
 @IsTest static void p13() { go('Identity User',false); }
 @IsTest static void p14() { go('Work.com Only User',false); }
 @IsTest static void p15() { go('Cross Org Data Proxy User',false); }
 @IsTest static void p16() { go('Analytics Cloud Integration User',false); }
 @IsTest static void p17() { go('Analytics Cloud Security User',false); }
 @IsTest static void p18() { go('CPQ Integration User',false); }
 @IsTest static void p19() { go('B2B Reordering Portal Buyer Profile',false); }
 @IsTest static void p20() { go('Chatter Free User',false); }
 @IsTest static void p21() { go('Chatter Moderator User',false); }
 @IsTest static void p22() { go('Chatter External User',false); }
 @IsTest static void p23() { go('Customer Community User',false); }
 @IsTest static void p24() { go('Customer Community Login User',false); }
 @IsTest static void p25() { go('Customer Community Plus User',false); }
 @IsTest static void p26() { go('Customer Community Plus Login User',false); }
 @IsTest static void p27() { go('Partner Community User',false); }
 @IsTest static void p28() { go('Partner Community Login User',false); }
 @IsTest static void p29() { go('External Identity User',false); }
 @IsTest static void p30() { go('External Apps Login User',false); }
 @IsTest static void p31() { go('High Volume Customer Portal',false); }
 @IsTest static void p32() { go('High Volume Customer Portal User',false); }
 @IsTest static void p33() { go('Customer Portal Manager Standard',false); }
 @IsTest static void p34() { go('Customer Portal Manager Custom',false); }
 @IsTest static void p35() { go('Gold Partner User',false); }
 @IsTest static void p36() { go('Silver Partner User',false); }
 @IsTest static void p37() { go('Authenticated Website',false); }
 @IsTest static void m00() { go('System Administrator',true); }
 @IsTest static void m01() { go('Standard User',true); }
 @IsTest static void m02() { go('Marketing User',true); }
 @IsTest static void m03() { go('Contract Manager',true); }
 @IsTest static void m04() { go('Solution Manager',true); }
 @IsTest static void m05() { go('Read Only',true); }
 @IsTest static void m06() { go('Standard Platform User',true); }
}
