String o = '';
try{Object l=JSON.deserializeStrict('[{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}]', List<SObject>.class); o+='ow4.listsobjstrict.g-name-extra=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobjstrict.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
