@IsTest private class L2Enf {
 static void go(String p,String ps){ User u=L2P.actor(p); if(ps!=null) L2P.grant(u,ps); List<String> r=new List<String>(); System.runAs(u){ for(Integer k=0;k<9;k++) r.add(L2P.op('k'+k,k)); } System.assert(false,'ENF|'+p+'/'+ps+'\n'+String.join(r,'\n')); }
 @IsTest static void e0() { go('PermBare',null); }
 @IsTest static void e1() { go('PermBare','PermPsRead'); }
 @IsTest static void e2() { go('PermBare','PermPsObj'); }
 @IsTest static void e3() { go('PermBare','PermPsFull'); }
 @IsTest static void e4() { go('PermPart',null); }
 @IsTest static void e5() { go('PermPart','PermPsRead'); }
 @IsTest static void e6() { go('PermPart','PermPsObj'); }
 @IsTest static void e7() { go('PermPart','PermPsFull'); }
 @IsTest static void e8() { go('PermObj',null); }
 @IsTest static void e9() { go('PermObj','PermPsRead'); }
 @IsTest static void e10() { go('PermObj','PermPsObj'); }
 @IsTest static void e11() { go('PermObj','PermPsFull'); }
 @IsTest static void e12() { go('Standard User',null); }
 @IsTest static void e13() { go('Standard User','PermPsRead'); }
 @IsTest static void e14() { go('Standard User','PermPsObj'); }
 @IsTest static void e15() { go('Standard User','PermPsFull'); }
 @IsTest static void e16() { go('PermPlat',null); }
 @IsTest static void e17() { go('PermPlat','PermPsRead'); }
 @IsTest static void e18() { go('PermPlat','PermPsObj'); }
 @IsTest static void e19() { go('PermPlat','PermPsFull'); }
}
