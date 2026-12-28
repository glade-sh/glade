@IsTest private class EvalNull {
private class EvalException extends Exception {}
    @IsTest static void nullString() {
        Account rec=new Account(); String m=null; String s='ok'; EvalState.trail+='string;'; try { rec.addError(m); } catch(Exception ex) { s=EvalState.caught(ex); } System.assert(false,EvalState.trail+s+'|'+EvalState.errors(rec));
    }
    @IsTest static void nullException() {
        Account rec=new Account(); Exception e=null; String s='ok'; EvalState.trail+='exception;'; try { rec.addError(e); } catch(Exception ex) { s=EvalState.caught(ex); } System.assert(false,EvalState.trail+s+'|'+EvalState.errors(rec));
    }
    @IsTest static void controlText() {
        Account a=new Account(); a.addError('ok'); System.assertEquals('ok',a.getErrors()[0].getMessage());
    }
    @IsTest static void controlException() {
        Account a=new Account(); a.addError(new EvalException('ok')); System.assertEquals(1,a.getErrors().size());
    }
}
