@IsTest private class __CLASS_NAME__ {
    @IsTest static void denied0() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'AdditionalNumber','ApexEmailNotification','ApexTestResult'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void mixed0() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','AdditionalNumber','ApexEmailNotification','ApexTestResult','Profile','Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void denied1() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'ApexTestRunResult','AuthProvider','ChatterExtension'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void mixed1() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','ApexTestRunResult','AuthProvider','ChatterExtension','Profile','Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void denied2() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'CustomBrandAsset','EmailServicesFunction','ExternalDataUserAuth'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void mixed2() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','CustomBrandAsset','EmailServicesFunction','ExternalDataUserAuth','Profile','Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void denied3() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Folder','LightningOnboardingConfig','MobileSettingsAssignment'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void mixed3() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','Folder','LightningOnboardingConfig','MobileSettingsAssignment','Profile','Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void denied4() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'MyDomainDiscoverableLogin','PaymentGatewayProvider','PrivacyPolicyDefinition'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void mixed4() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','MyDomainDiscoverableLogin','PaymentGatewayProvider','PrivacyPolicyDefinition','Profile','Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void denied5() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Prompt','PromptVersion','ThreatDetectionFeedback'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void mixed5() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','Prompt','PromptVersion','ThreatDetectionFeedback','Profile','Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void denied6() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'TransactionSecurityPolicy'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void mixed6() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','TransactionSecurityPolicy','Profile','Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void accepted() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void nullFirst() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Null','Account','Populated'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void nullLast() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Populated','Account','Null'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void triggerError() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','Populated','BadAccount','Profile'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void required() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'BlankAccount','Populated','Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
}
