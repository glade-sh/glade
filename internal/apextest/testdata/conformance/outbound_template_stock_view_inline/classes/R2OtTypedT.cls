@IsTest(SeeAllData=true) private class R2OtTypedT {
    @IsTest static void probe() { String out;try{List<OutboundEngagementTmplView> r=[SELECT Id FROM OutboundEngagementTmplView LIMIT 1];out='rows:'+r.size();}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} System.assert(false,'R2|'+out); }
}
