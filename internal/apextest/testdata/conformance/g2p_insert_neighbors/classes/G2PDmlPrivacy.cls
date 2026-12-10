@IsTest private class __CLASS_NAME__ {
 @IsTest static void versionedDraft(){
 Schema.SObjectType token=Schema.getGlobalDescribe().get('PrivacyPolicyDefinition');
 List<String> output=new List<String>{'present='+String.valueOf(token!=null)};
 if(token!=null) {
   Integer st=Limits.getDmlStatements(),n=Limits.getDmlRows();
   try{SObject draft=token.newSObject(); insert draft;output.add('inserted');}catch(Exception issue){output.add(issue.getTypeName()+':'+issue.getMessage());}
   output.add(G2PDmlTools.delta(st,n));st=Limits.getDmlStatements();n=Limits.getDmlRows();
   try{output.add(G2PDmlTools.result(Database.insert(token.newSObject(),false)));}catch(Exception issue){output.add(issue.getTypeName()+':'+issue.getMessage());}
   output.add(G2PDmlTools.delta(st,n));st=Limits.getDmlStatements();n=Limits.getDmlRows();
   try{output.add(G2PDmlTools.describeResults(Database.insert(new List<SObject>{token.newSObject(),new Account(Name='g2p-writable')},false)));}catch(Exception issue){output.add(issue.getTypeName()+':'+issue.getMessage());}
   output.add(G2PDmlTools.delta(st,n));output.add('saved='+[SELECT COUNT() FROM Account WHERE Name='g2p-writable']);
 }
 System.assert(false,'G2P|'+String.join(output,';'));
 }
}
