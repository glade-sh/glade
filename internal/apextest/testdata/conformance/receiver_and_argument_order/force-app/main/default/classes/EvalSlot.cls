@IsTest private class EvalSlot {

    @IsTest static void assign() {
        List<Integer> held=new List<Integer>{0}; EvalState.trail+='begin;'; Integer b=Limits.getHeapSize(); held[0] = Limits.getHeapSize(); System.assert(false,EvalState.trail+b+'|'+held[0]+'|delta='+(held[0]-b));
    }
    @IsTest static void compound() {
        List<Integer> held=new List<Integer>{0}; EvalState.trail+='begin;'; Integer b=Limits.getHeapSize(); held[0] += Limits.getHeapSize(); System.assert(false,EvalState.trail+b+'|'+held[0]+'|delta='+(held[0]-b));
    }
    @IsTest static void control() {
        List<Integer> held=new List<Integer>{0}; held[0]=1; held[0]+=2; System.assertEquals(3,held[0]);
    }
}
