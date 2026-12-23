@IsTest(SeeAllData=false) private class R2OtTokenF {
    @IsTest static void probe() { String out;try{Schema.SObjectType v=OutboundEngagementTmplView.SObjectType;out=String.valueOf(v);}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} System.assert(false,'R2|'+out); }
}
