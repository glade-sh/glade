@IsTest(SeeAllData=false) private class R2OtSchematokenF {
    @IsTest static void probe() { String out;try{Schema.SObjectType v=Schema.SObjectType.OutboundEngagementTmplView.getSObjectType();out=String.valueOf(v);}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} System.assert(false,'R2|'+out); }
}
