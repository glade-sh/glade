@IsTest private class FxProbeTest {
 @IsTest static void observeMatchesGlade() {
  Map<String,String> expected=new Map<String,String>{
   'outrec/dynnull'=>null,'outrec/dynomit'=>null,'outrec/invnull'=>null,'outrec/invomit'=>null,
   'decide/dynomit'=>'null','decide/invnull'=>'null',
   'readfield/dynomit'=>null,'readfield/invnull'=>null,
   'local/dyn'=>null,'local/inv'=>null,
   'fresh/dynnull'=>null,'fresh/dynomit'=>null,'fresh/invnull'=>null,'fresh/invomit'=>null};
  Map<String,String> actual=FxProbe.observe();
  List<String> diffs=new List<String>();
  for(String key:expected.keySet()) {
   if(actual.get(key)!=expected.get(key)) diffs.add(key+'='+actual.get(key));
  }
  diffs.sort();
  System.assertEquals('',String.join(diffs,';'),'OBS|'+JSON.serialize(actual));
 }
}
