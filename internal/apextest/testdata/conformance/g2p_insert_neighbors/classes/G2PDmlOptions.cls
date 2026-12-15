@IsTest private class __CLASS_NAME__ {
    @IsTest static void single() {
List<String> output=new List<String>();
    for(String name : new List<String>{'Account','Populated'}) {
        SObject record=G2PDmlTools.draft(name);
        if(record==null) {output.add(name+'=unavailable');continue;}
        Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
        String val;
        try {Database.DMLOptions o=new Database.DMLOptions();o.optAllOrNone=false;val=G2PDmlTools.result(Database.insert(record,o));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
        output.add(name+'='+val+G2PDmlTools.delta(st,rows));
    }
    System.assert(false,'G2P|'+String.join(output,';'));
    }
    @IsTest static void mixed() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','ChatterExtension'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {Database.DMLOptions o=new Database.DMLOptions();o.optAllOrNone=false;val=G2PDmlTools.describeResults(Database.insert(records,o));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
    @IsTest static void writable() {
List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {Database.DMLOptions o=new Database.DMLOptions();o.optAllOrNone=false;val=G2PDmlTools.describeResults(Database.insert(records,o));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
    }
}
