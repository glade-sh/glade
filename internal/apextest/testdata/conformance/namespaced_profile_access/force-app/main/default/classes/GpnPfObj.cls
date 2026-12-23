@IsTest private class GpnPfObj {
 static void go(String p,Boolean m){ String s=GpnPfUtil.objects(p,m); System.assert(false,'OBJ|'+p+(m?' +mk':'')+'|'+s); }
 @IsTest static void p00() { go('System Administrator',false); }
 @IsTest static void p01() { go('Standard User',false); }
 @IsTest static void p02() { go('Marketing User',false); }
 @IsTest static void p03() { go('Contract Manager',false); }
 @IsTest static void p04() { go('Solution Manager',false); }
 @IsTest static void p06() { go('Standard Platform User',false); }
 @IsTest static void m00() { go('System Administrator',true); }
 @IsTest static void m01() { go('Standard User',true); }
 @IsTest static void m02() { go('Marketing User',true); }
 @IsTest static void m03() { go('Contract Manager',true); }
 @IsTest static void m04() { go('Solution Manager',true); }
}
