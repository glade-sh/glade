List<SObject> records=new List<SObject>();
    for(String name : new List<String>{'Account','ApexTestRunResult','AuthProvider','ChatterExtension','Profile','Account'}) records.add(G2PDmlTools.draft(name));
    Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
    String val;
    try {val=G2PDmlTools.describeResults(Database.insert(records,false));} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
    String counts=G2PDmlTools.delta(st,rows);
    Integer saved=[SELECT COUNT() FROM Account WHERE Name='g2p-writable'];
    System.assert(false,'G2P|'+val+counts+'|saved='+saved);
