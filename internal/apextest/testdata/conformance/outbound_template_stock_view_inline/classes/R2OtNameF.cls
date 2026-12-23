@IsTest(SeeAllData=false) private class R2OtNameF {
    @IsTest static void probe() { String out;try{List<SObject> r=[SELECT Id,Name FROM OutboundEngagementTmplView LIMIT 1];out='rows:'+r.size();}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} System.assert(false,'R2|'+out); }
}
