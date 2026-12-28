@IsTest private class EvalGetter {
    class Item { Integer n=1; }
    class Box { Item item=new Item(); Item chosen { get { EvalState.trail+='chosen;'; return item; } } }
    static Integer v(){ EvalState.trail+='v;'; return 2; }
    @IsTest static void readWrite() {
        List<Box> boxes=new List<Box>{new Box()}; (boxes[0].chosen).n += v(); System.assert(false,EvalState.trail+'|n='+boxes[0].item.n);
    }
    @IsTest static void control() {
        List<Box> boxes=new List<Box>{new Box()}; boxes[0].item.n+=v(); System.assertEquals(3,boxes[0].item.n);
    }
}
