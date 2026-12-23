@IsTest(SeeAllData=false) private class R2OtCountF {
    @IsTest static void probe() { String out;try{Integer r=[SELECT COUNT() FROM OutboundEngagementTmplView];out='count:'+r;}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} System.assert(false,'R2|'+out); }
}
