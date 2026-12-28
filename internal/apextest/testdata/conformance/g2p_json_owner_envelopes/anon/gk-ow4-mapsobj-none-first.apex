String o = '';
try{Map<String,SObject> m=(Map<String,SObject>)JSON.deserialize('{"k":{"attributes":{"type":"Case"},"Owner":{"FirstName":"Ada"}}}', Map<String,SObject>.class); o+='ow4.mapsobj.none-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.mapsobj.none-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
