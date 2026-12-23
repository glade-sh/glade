public class R2Work {
 public static Integer spinMs=0; public static Integer loops=0; public static String note=''; public static Boolean readInTrigger=false;
 public static void spin(Integer ms){ Integer from1=Limits.getCpuTime(); Integer c=0; while(Limits.getCpuTime()-from1<ms){c++;} }
 public static void loop(Integer n){ Integer c=0; for(Integer i=0;i<n;i++){c=Math.mod(c+i,7);} }
 public static void inTrigger(){ if(loops>0) loop(loops); if(spinMs>0) spin(spinMs); if(readInTrigger) note+='trigger='+Limits.getCpuTime()+' '; }
}