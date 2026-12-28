String o = '';
try{List<SObject> l=(List<SObject>)JSON.deserialize('[{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}]', List<SObject>.class); o+='ow4.listsobj.g-name-extra=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobj.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
