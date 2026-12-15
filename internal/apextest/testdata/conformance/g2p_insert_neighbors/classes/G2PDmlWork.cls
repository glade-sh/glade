@IsTest private class __CLASS_NAME__ {
    @IsTest static void single() {
List<String> output=new List<String>();
    for(String name : new List<String>{'Account','Populated'}) {
        SObject record=G2PDmlTools.draft(name);
        if(record==null) {output.add(name+'=unavailable');continue;}
        Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
        String val;
        try {Database.UnitOfWork w=new Database.UnitOfWork(); Database.SaveResult r=w.insertRecord(record);val=G2PDmlTools.result(r);w.commitWork();val+='/'+G2PDmlTools.result(r);} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
        output.add(name+'='+val+G2PDmlTools.delta(st,rows));
    }
    System.assert(false,'G2P|'+String.join(output,';'));
    }
    @IsTest static void mixed() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','ChatterExtension'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {Database.UnitOfWork w=new Database.UnitOfWork();List<Database.SaveResult> r=w.insertRecords(records);val=G2PDmlTools.describeResults(r);w.commitWork();val+='/'+G2PDmlTools.describeResults(r);} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void writable() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {Database.UnitOfWork w=new Database.UnitOfWork();List<Database.SaveResult> r=w.insertRecords(records);val=G2PDmlTools.describeResults(r);w.commitWork();val+='/'+G2PDmlTools.describeResults(r);} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
}
