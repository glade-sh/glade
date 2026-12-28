String o = '';
try{Object l=JSON.deserializeStrict('[{"attributes":{"type":"Case"},"Owner":{"Bogus":"x","attributes":{"type":"User"}}}]', List<SObject>.class); o+='ow4.listsobjstrict.u-bogus=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobjstrict.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
