@IsTest private class L6Objs {
 static void go(String p){ User u=L2P.actor(p); List<String> r=new List<String>(); System.runAs(u){ for(String k:new List<String>{'account','campaign','case','contact','lead','opportunity','pricebook2','product2'}) r.add(k+'='+L2P.o(Schema.getGlobalDescribe().get(k).getDescribe())); } System.assert(false,'STD|x '+String.join(r,',')); }
 @IsTest static void bare() { go('PermBare'); }
 @IsTest static void platform() { go('PermPlat'); }
 @IsTest static void standard() { go('Standard User'); }
}
