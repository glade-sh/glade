@IsTest private class G2P579TestV50 {  @IsTest static void probe() { Map<String,String> vals = new Map<String,String>();
List<String> samples = new List<String>{'a010e0b00000001','a010é0b00000001','a010é0b0000001','a010a0é00000001','a010a0é0000001','a0100é000000001','a01000000000001','a0100000000000','a010é0000000001','a010é000000001','a010é0000000001AAA'};
for(Integer i=0;i<samples.size();i++) { String raw=samples[i]; Object boxed=raw;
try { Id converted = raw; vals.put('assign'+i,'ok|'+String.valueOf(converted)); } catch(Exception e) { vals.put('assign'+i,e.getTypeName()+'|'+e.getMessage()); }
try { Id converted = Id.valueOf(raw); vals.put('value'+i,'ok|'+String.valueOf(converted)); } catch(Exception e) { vals.put('value'+i,e.getTypeName()+'|'+e.getMessage()); }
}
System.assert(false, 'G2P|' + JSON.serialize(vals)); } }
