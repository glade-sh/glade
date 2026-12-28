@IsTest private class EvalControls {
    @IsTest static void substringControl(){ String s='old'; System.assertEquals('old',s.substring(0)); }
    @IsTest static void receiverControl(){ Account a=new Account(Name='a'); a.addError('ok'); System.assertEquals(1,a.getErrors().size()); }
    @IsTest static void nullControl(){ Account a=new Account(); a.addError('ok'); System.assertEquals('ok',a.getErrors()[0].getMessage()); }
    @IsTest static void parentControl(){ Account a=new Account(Parent=new Account(Name='A')); a.Parent.Name+='x'; System.assertEquals('Ax',a.Parent.Name); }
    @IsTest static void heapControl(){ List<Integer> held=new List<Integer>{0}; held[0]=Limits.getHeapSize(); System.assert(held[0]>0); }
    private class Box { Integer n=1; }
    @IsTest static void boxControl(){ List<Box> boxes=new List<Box>{new Box()}; boxes[0].n+=2; System.assertEquals(3,boxes[0].n); }
}
