@IsTest private class EvalReceiver {

    @IsTest static void cold() {
        EvalState.trail+='call;';
        String s=EvalState.text.substring(EvalCold.startAt);
        System.assert(false,EvalState.trail+'result='+s+'|now='+EvalState.text);
    }
    @IsTest static void warm() {
        Integer i=EvalCold.startAt; EvalState.text='old'; System.assertEquals('old',EvalState.text.substring(EvalCold.startAt));
    }
}
