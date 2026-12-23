@IsTest private class WdProbeTest {
 @IsTest static void observeMatchesGlade() {
  Map<String,String> expected=new Map<String,String>{
   'local/dyn'=>'null','local/inv'=>'null',
   'readfield/dynnull'=>null,'readfield/invomit'=>'failed',
   'decide/dynnull'=>'null','decide/invomit'=>'failed',
   'two/dynnull'=>'null','two/invnull'=>'null','two/invomit'=>'null',
   'outrec/dynnull'=>'record','outrec/invnull'=>'record','outrec/invomit'=>'failed'};
  for(Integer v=50;v<=68;v++) { expected.put('flowapi/'+v+'/dynnull','null'); expected.put('flowapi/'+v+'/invnull','null'); }
  Map<String,String> actual=WdProbe.observe();
  List<String> diffs=new List<String>();
  for(String key:expected.keySet()) {
   if(actual.get(key)!=expected.get(key)) diffs.add(key+'='+actual.get(key));
  }
  diffs.sort();
  System.assertEquals('',String.join(diffs,';'),'OBS|'+JSON.serialize(actual));
 }
}
