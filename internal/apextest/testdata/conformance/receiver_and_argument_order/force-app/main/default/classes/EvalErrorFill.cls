@IsTest private class EvalErrorFill {
    private static Account rec;
    private static String fill(){ EvalState.trail+='fill;'; rec=new Account(Name='filled'); return 'set'; }
    @IsTest static void receiver() {
        Account first=new Account(Name='first'); Account b=new Account(Name='second'); rec=null;
        String outcome='ok';
        EvalState.trail+='call;';
        try { rec.addError(fill()); } catch(Exception ex) { outcome=EvalState.caught(ex); }
        System.assert(false,EvalState.trail+outcome+'|first='+EvalState.errors(first)+'|second='+EvalState.errors(b)+'|now='+EvalState.errors(rec));
    }
    @IsTest static void control() {
        Account a=new Account(Name='control'); a.addError('good'); System.assertEquals('good',a.getErrors()[0].getMessage());
    }
}
