List<String> output=new List<String>();
    for(String name : new List<String>{'ApexTestRunResult','AuthProvider','ChatterExtension'}) {
        SObject record=G2PDmlTools.draft(name);
        if(record==null) {output.add(name+'=unavailable');continue;}
        Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows();
        String val;
        try {insert as user record;val='inserted:'+String.valueOf(record.Id!=null);} catch(Exception issue) {val=issue.getTypeName()+':'+issue.getMessage();}
        output.add(name+'='+val+G2PDmlTools.delta(st,rows));
    }
    System.assert(false,'G2P|'+String.join(output,';'));
