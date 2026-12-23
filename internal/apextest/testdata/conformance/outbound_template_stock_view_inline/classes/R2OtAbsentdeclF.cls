@IsTest(SeeAllData=false) private class R2OtAbsentdeclF {
    @IsTest static void probe() { String out;try{R2AbsentTmplView v;out='null:'+(v==null);}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} System.assert(false,'R2|'+out); }
}
