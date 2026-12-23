@IsTest private class L2Desc {
 static void go(String p){ User u=L2P.actor(p); List<String> r=new List<String>(); System.runAs(u){ for(Schema.SObjectType t:L2P.TYPES) r.add(L2P.all(t)); } System.assert(false,'DESC|'+p+'\n'+String.join(r,'\n')); }
 @IsTest static void p0() { go('PermBare'); }
 @IsTest static void p1() { go('PermPlat'); }
 @IsTest static void p2() { go('PermPart'); }
 @IsTest static void p3() { go('PermObj'); }
 @IsTest static void p4() { go('Standard User'); }
 @IsTest static void p5() { go('Minimum Access - Salesforce'); }
 @IsTest static void p6() { go('System Administrator'); }
 @IsTest static void p7() { go('Read Only'); }
 @IsTest static void p8() { go('Standard Platform User'); }
}
