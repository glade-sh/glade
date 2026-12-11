@IsTest private class G2P578TestV50 { private static Id typed(Id item) { return item; } @IsTest static void probe() { Map<String,String> vals = new Map<String,String>();
List<String> samples = new List<String>{'001000000000001','A01000000000001','a010a0b00000001','a010a0000000001','a010!0b00000001','a01000b00000001'};
for(Integer i=0;i<samples.size();i++) { String raw=samples[i]; Object boxed=raw;
try { Id converted = Id.valueOf(raw,false); vals.put('flag'+i,'ok|'+String.valueOf(converted)); } catch(Exception e) { vals.put('flag'+i,e.getTypeName()+'|'+e.getMessage()); }
try { Id converted = typed(raw); vals.put('arg'+i,'ok|'+String.valueOf(converted)); } catch(Exception e) { vals.put('arg'+i,e.getTypeName()+'|'+e.getMessage()); }
try { Id converted = (Id)boxed; vals.put('boxed'+i,'ok|'+String.valueOf(converted)); } catch(Exception e) { vals.put('boxed'+i,e.getTypeName()+'|'+e.getMessage()); }
}
System.assert(false, 'G2P|' + JSON.serialize(vals)); } }
