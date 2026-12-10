public class G2P577HelperV50 { public static Map<String,String> observe() { Map<String,String> vals = new Map<String,String>();
List<String> samples = new List<String>{'001000000000001','A01000000000001','a010a0b00000001','a010a0000000001','a010!0b00000001','a01000b00000001'};
for(Integer i=0;i<samples.size();i++) { String raw=samples[i]; Object boxed=raw;
try { Id converted = raw; vals.put('assign'+i,'ok|'+String.valueOf(converted)); } catch(Exception e) { vals.put('assign'+i,e.getTypeName()+'|'+e.getMessage()); }
try { Id converted = (Id)raw; vals.put('cast'+i,'ok|'+String.valueOf(converted)); } catch(Exception e) { vals.put('cast'+i,e.getTypeName()+'|'+e.getMessage()); }
try { Id converted = Id.valueOf(raw); vals.put('value'+i,'ok|'+String.valueOf(converted)); } catch(Exception e) { vals.put('value'+i,e.getTypeName()+'|'+e.getMessage()); }
}
 return vals; } }
