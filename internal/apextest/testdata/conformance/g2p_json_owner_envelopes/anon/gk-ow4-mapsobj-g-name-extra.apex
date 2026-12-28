String o = '';
try{Map<String,SObject> m=(Map<String,SObject>)JSON.deserialize('{"k":{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}}', Map<String,SObject>.class); o+='ow4.mapsobj.g-name-extra=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.mapsobj.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
