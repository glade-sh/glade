String o = '';
try{Map<String,SObject> m=(Map<String,SObject>)JSON.deserialize('{"k":{"attributes":{"type":"Case"},"Owner":{"Bogus":"x","attributes":{"type":"User"}}}}', Map<String,SObject>.class); o+='ow4.mapsobj.u-bogus=OK '+JSON.serialize(m)+'\n';}catch(Exception e){o+='ow4.mapsobj.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
