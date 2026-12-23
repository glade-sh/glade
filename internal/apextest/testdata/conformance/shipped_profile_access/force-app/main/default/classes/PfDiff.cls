@IsTest private class PfDiff {
 static void go(String p,String k){ User a=PfUtil.actor('Standard User',false); User u=PfUtil.actor(p,false); Map<String,String> x=PfUtil.fields(a,k); Map<String,String> y=PfUtil.fields(u,k); List<String> n=new List<String>(x.keySet()); n.sort(); List<String> r=new List<String>(); for(String s:n) if(x.get(s)!=y.get(s)) r.add(s+'='+y.get(s)); System.assert(false,'DIFF|'+p+'|'+k+' '+n.size()+' '+String.join(r,',')); }
 @IsTest static void d2_account() { go('Marketing User','account'); }
 @IsTest static void d2_campaign() { go('Marketing User','campaign'); }
 @IsTest static void d2_case() { go('Marketing User','case'); }
 @IsTest static void d2_contact() { go('Marketing User','contact'); }
 @IsTest static void d2_lead() { go('Marketing User','lead'); }
 @IsTest static void d2_opportunity() { go('Marketing User','opportunity'); }
 @IsTest static void d2_pricebook2() { go('Marketing User','pricebook2'); }
 @IsTest static void d2_product2() { go('Marketing User','product2'); }
 @IsTest static void d3_account() { go('Contract Manager','account'); }
 @IsTest static void d3_campaign() { go('Contract Manager','campaign'); }
 @IsTest static void d3_case() { go('Contract Manager','case'); }
 @IsTest static void d3_contact() { go('Contract Manager','contact'); }
 @IsTest static void d3_lead() { go('Contract Manager','lead'); }
 @IsTest static void d3_opportunity() { go('Contract Manager','opportunity'); }
 @IsTest static void d3_pricebook2() { go('Contract Manager','pricebook2'); }
 @IsTest static void d3_product2() { go('Contract Manager','product2'); }
 @IsTest static void d4_account() { go('Solution Manager','account'); }
 @IsTest static void d4_campaign() { go('Solution Manager','campaign'); }
 @IsTest static void d4_case() { go('Solution Manager','case'); }
 @IsTest static void d4_contact() { go('Solution Manager','contact'); }
 @IsTest static void d4_lead() { go('Solution Manager','lead'); }
 @IsTest static void d4_opportunity() { go('Solution Manager','opportunity'); }
 @IsTest static void d4_pricebook2() { go('Solution Manager','pricebook2'); }
 @IsTest static void d4_product2() { go('Solution Manager','product2'); }
 @IsTest static void d5_account() { go('Read Only','account'); }
 @IsTest static void d5_campaign() { go('Read Only','campaign'); }
 @IsTest static void d5_case() { go('Read Only','case'); }
 @IsTest static void d5_contact() { go('Read Only','contact'); }
 @IsTest static void d5_lead() { go('Read Only','lead'); }
 @IsTest static void d5_opportunity() { go('Read Only','opportunity'); }
 @IsTest static void d5_pricebook2() { go('Read Only','pricebook2'); }
 @IsTest static void d5_product2() { go('Read Only','product2'); }
}
