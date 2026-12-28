@IsTest private class EvalParent {
    static Account oldParent=new Account(Name='A'),newParent=new Account(Name='B');
    static List<Account> rows=new List<Account>{new Account(Parent=oldParent)};
    static String move(){ EvalState.trail+='move;'; rows[0].Parent=newParent; return 'x'; }
    @IsTest static void moved() {
        EvalState.trail+='begin;'; rows[0].Parent.Name += move(); System.assert(false,EvalState.trail+'|old='+oldParent.Name+'|new='+newParent.Name+'|current='+rows[0].Parent.Name);
    }
    @IsTest static void control() {
        rows[0].Parent.Name += 'x'; System.assertEquals('Ax',oldParent.Name);
    }
}
