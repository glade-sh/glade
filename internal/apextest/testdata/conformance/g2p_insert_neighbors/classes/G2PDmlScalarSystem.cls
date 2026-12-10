@IsTest private class __CLASS_NAME__ {
    @IsTest static void controls() {
List<String> output=new List<String>();
    for(String name : new List<String>{'Account','BlankAccount','Populated'}) {
        SObject record=G2PDmlTools.draft(name);
        if(record==null) {output.add(name+'=unavailable');continue;}
        Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
        String val;
        try {val=G2PDmlTools.result(Database.insert(record,false,AccessLevel.SYSTEM_MODE));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
        output.add(name+'='+val+G2PDmlTools.delta(st,rows));
    }
    System.assert(false,'G2P|'+String.join(output,';'));
    }
    @IsTest static void group0() {
List<String> output=new List<String>();
    for(String name : new List<String>{'AdditionalNumber','ApexEmailNotification','ApexTestResult'}) {
        SObject record=G2PDmlTools.draft(name);
        if(record==null) {output.add(name+'=unavailable');continue;}
        Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
        String val;
        try {val=G2PDmlTools.result(Database.insert(record,false,AccessLevel.SYSTEM_MODE));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
        output.add(name+'='+val+G2PDmlTools.delta(st,rows));
    }
    System.assert(false,'G2P|'+String.join(output,';'));
    }
    @IsTest static void group1() {
List<String> output=new List<String>();
    for(String name : new List<String>{'ApexTestRunResult','AuthProvider','ChatterExtension'}) {
        SObject record=G2PDmlTools.draft(name);
        if(record==null) {output.add(name+'=unavailable');continue;}
        Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
        String val;
        try {val=G2PDmlTools.result(Database.insert(record,false,AccessLevel.SYSTEM_MODE));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
        output.add(name+'='+val+G2PDmlTools.delta(st,rows));
    }
    System.assert(false,'G2P|'+String.join(output,';'));
    }
    @IsTest static void group2() {
List<String> output=new List<String>();
    for(String name : new List<String>{'CustomBrandAsset','EmailServicesFunction','ExternalDataUserAuth'}) {
        SObject record=G2PDmlTools.draft(name);
        if(record==null) {output.add(name+'=unavailable');continue;}
        Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
        String val;
        try {val=G2PDmlTools.result(Database.insert(record,false,AccessLevel.SYSTEM_MODE));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
        output.add(name+'='+val+G2PDmlTools.delta(st,rows));
    }
    System.assert(false,'G2P|'+String.join(output,';'));
    }
    @IsTest static void group3() {
List<String> output=new List<String>();
    for(String name : new List<String>{'Folder','LightningOnboardingConfig','MobileSettingsAssignment'}) {
        SObject record=G2PDmlTools.draft(name);
        if(record==null) {output.add(name+'=unavailable');continue;}
        Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
        String val;
        try {val=G2PDmlTools.result(Database.insert(record,false,AccessLevel.SYSTEM_MODE));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
        output.add(name+'='+val+G2PDmlTools.delta(st,rows));
    }
    System.assert(false,'G2P|'+String.join(output,';'));
    }
    @IsTest static void group4() {
List<String> output=new List<String>();
    for(String name : new List<String>{'MyDomainDiscoverableLogin','PaymentGatewayProvider','PrivacyPolicyDefinition'}) {
        SObject record=G2PDmlTools.draft(name);
        if(record==null) {output.add(name+'=unavailable');continue;}
        Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
        String val;
        try {val=G2PDmlTools.result(Database.insert(record,false,AccessLevel.SYSTEM_MODE));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
        output.add(name+'='+val+G2PDmlTools.delta(st,rows));
    }
    System.assert(false,'G2P|'+String.join(output,';'));
    }
    @IsTest static void group5() {
List<String> output=new List<String>();
    for(String name : new List<String>{'Prompt','PromptVersion','ThreatDetectionFeedback'}) {
        SObject record=G2PDmlTools.draft(name);
        if(record==null) {output.add(name+'=unavailable');continue;}
        Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
        String val;
        try {val=G2PDmlTools.result(Database.insert(record,false,AccessLevel.SYSTEM_MODE));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
        output.add(name+'='+val+G2PDmlTools.delta(st,rows));
    }
    System.assert(false,'G2P|'+String.join(output,';'));
    }
    @IsTest static void group6() {
List<String> output=new List<String>();
    for(String name : new List<String>{'TransactionSecurityPolicy'}) {
        SObject record=G2PDmlTools.draft(name);
        if(record==null) {output.add(name+'=unavailable');continue;}
        Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
        String val;
        try {val=G2PDmlTools.result(Database.insert(record,false,AccessLevel.SYSTEM_MODE));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
        output.add(name+'='+val+G2PDmlTools.delta(st,rows));
    }
    System.assert(false,'G2P|'+String.join(output,';'));
    }
}
