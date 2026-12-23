@IsTest private class L2Grant {
 static String six(String l){ return l+':'+L2P.o(PermAlpha__c.SObjectType.getDescribe())+L2P.f(PermAlpha__c.Flag__c.getDescribe())+L2P.f(PermAlpha__c.Txt__c.getDescribe())+L2P.f(PermAlpha__c.Req__c.getDescribe())+L2P.f(PermAlpha__c.Name.getDescribe())+'/'+L2P.o(Schema.getGlobalDescribe().get('permalpha__c').getDescribe()); }
 static void go(String p){ User u=L2P.actor(p); List<String> r=new List<String>{six('self')}; System.runAs(u){ r.add(six('none')); } for(String s:new List<String>{'PermPsEmpty','PermPsRead','PermPsObj'}){ L2P.grant(u,s); System.runAs(u){ r.add(six(s)); } } insert new FieldPermissions(ParentId=[SELECT Id FROM PermissionSet WHERE Name='PermPsObj'].Id,SobjectType='PermAlpha__c',Field='PermAlpha__c.Flag__c',PermissionsRead=true,PermissionsEdit=false); System.runAs(u){ r.add(six('fieldAdded')); } L2P.grant(u,'PermPsFull'); System.runAs(u){ r.add(six('full')); } delete [SELECT Id FROM PermissionSetAssignment WHERE AssigneeId=:u.Id AND PermissionSet.Name LIKE 'PermPs%']; System.runAs(u){ r.add(six('revoked')); } r.add(six('selfAfter')); System.assert(false,'GRANT|'+p+' '+String.join(r,';')); }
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
