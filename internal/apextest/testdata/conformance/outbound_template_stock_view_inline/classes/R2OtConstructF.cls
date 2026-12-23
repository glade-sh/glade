@IsTest(SeeAllData=false) private class R2OtConstructF {
    @IsTest static void probe() { String out;try{SObject v=new OutboundEngagementTmplView();out=String.valueOf(v.getSObjectType());}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} System.assert(false,'R2|'+out); }
}
