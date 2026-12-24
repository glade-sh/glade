@IsTest private class BxJson {
 static Exception caught(String k){ try{ if(k=='math'){ Integer z=0; Integer y=1/z; } else if(k=='dml'){ insert new Account(); } else if(k=='list'){ List<Integer> l=new List<Integer>(); l.get(0); } }catch(Exception e){ return e; } return null; }
 static Exception mk(String k, Boolean c){ if(c) return caught(k); if(k=='math') return new MathException('m'); if(k=='dml') return new DmlException('m'); return new ListException('m'); }
 static String s(String route, Exception x){ try{ String out;
   if(route=='ser') out=JSON.serialize(x); else if(route=='pretty') out=JSON.serializePretty(x); else if(route=='list') out=JSON.serialize(new List<Object>{x}); else if(route=='map') out=JSON.serialize(new Map<String,Object>{'k'=>x});
   else { JSONGenerator g=JSON.createGenerator(false); if(route=='genObj') g.writeObject(x); else if(route=='genField'){ g.writeStartObject(); g.writeObjectField('e',x); g.writeEndObject(); } else g.writeObject(new List<Object>{x}); out=g.getAsString(); }
   return route+': '+(out==null?'NULL':out.replaceAll('[a-zA-Z0-9]{15,18}','ID').left(220)); }catch(Exception e){ return route+': CAUGHT '+e.getTypeName()+' '+e.getMessage().left(200); } }
 static void go(String k, Boolean c){ List<String> o=new List<String>(); for(String r:new List<String>{'ser','pretty','list','map','genObj','genField','genList'}) o.add(s(r,mk(k,c))); System.assert(false,'EX|'+k+'|caught='+c+'\n'+String.join(o,'\n')); }

 @IsTest static void math_new() { go('math',false); }
 @IsTest static void math_caught() { go('math',true); }
 @IsTest static void dml_new() { go('dml',false); }
 @IsTest static void dml_caught() { go('dml',true); }
 @IsTest static void list_new() { go('list',false); }
 @IsTest static void list_caught() { go('list',true); }
}
