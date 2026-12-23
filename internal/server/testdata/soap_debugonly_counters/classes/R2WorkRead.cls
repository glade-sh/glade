public class R2Work {
 public static Integer spinMs=0; public static Integer heapChars=0; public static String note=''; public static String held;
 public static void inTrigger(){ Integer from1=Limits.getCpuTime(); if(heapChars>0) held='x'.repeat(heapChars); Integer c=0; while(Limits.getCpuTime()-from1<spinMs){c++;} note+='[trigger in='+from1+' out='+Limits.getCpuTime()+' heap='+Limits.getHeapSize()+']'; }
}