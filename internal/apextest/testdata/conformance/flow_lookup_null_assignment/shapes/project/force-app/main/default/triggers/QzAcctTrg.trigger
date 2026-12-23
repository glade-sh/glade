trigger QzAcctTrg on Account (before insert) {
 for(Account item:Trigger.new) {
  if(item.Name=='Qz trig') {
   Map<String,Object> nul=new Map<String,Object>{'seedId'=>item.Description,'clearValue'=>null};
   Map<String,Object> omit=new Map<String,Object>{'seedId'=>item.Description};
   QzProbe.trig.put('trigger/dynnull',QzProbe.dyn('QzOutV62',nul,'outRec'));
   QzProbe.trig.put('trigger/dynomit',QzProbe.dyn('QzOutV62',omit,'outRec'));
   QzProbe.trig.put('trigger/invnull',QzProbe.inv('QzOutV62',nul,'outRec'));
   QzProbe.trig.put('trigger/invomit',QzProbe.inv('QzOutV62',omit,'outRec'));
  }
 }
}
