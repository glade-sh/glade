String o = '';
try{Map<String,SObject> m=(Map<String,SObject>)JSON.deserialize('{"k":{"attributes":{"type":"Case"},"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}}', Map<String,SObject>.class); o+='ow4.mapsobj.g-first=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.mapsobj.g-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
