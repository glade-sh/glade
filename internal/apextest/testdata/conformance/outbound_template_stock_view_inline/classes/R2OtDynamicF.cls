@IsTest(SeeAllData=false) private class R2OtDynamicF {
    @IsTest static void probe() { String out;try{List<SObject> r=Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1');out='rows:'+r.size();}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} System.assert(false,'R2|'+out); }
}
