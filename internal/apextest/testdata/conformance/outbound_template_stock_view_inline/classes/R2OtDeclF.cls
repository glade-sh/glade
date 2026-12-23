@IsTest(SeeAllData=false) private class R2OtDeclF {
    @IsTest static void probe() { String out;try{OutboundEngagementTmplView v;out='null:'+(v==null);}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} System.assert(false,'R2|'+out); }
}
