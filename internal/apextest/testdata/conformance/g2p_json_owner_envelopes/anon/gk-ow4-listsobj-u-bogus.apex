String o = '';
try{List<SObject> l=(List<SObject>)JSON.deserialize('[{"attributes":{"type":"Case"},"Owner":{"Bogus":"x","attributes":{"type":"User"}}}]', List<SObject>.class); o+='ow4.listsobj.u-bogus=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobj.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
