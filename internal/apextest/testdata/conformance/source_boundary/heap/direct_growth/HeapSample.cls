public class HeapSample implements Queueable {
    public void execute(QueueableContext context) {
        Integer h=Limits.getHeapSize();
        List<String> parts=new List<String>();
        String chunk='x'.repeat(100000);
        for(Integer i=0;i<1;i++){parts.add(chunk+i);}
        System.assert(false,h);
    }
}