String o = '';
try{Object l=JSON.deserializeStrict('[{"attributes":{"type":"Case"},"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}]', List<SObject>.class); o+='ow4.listsobjstrict.g-first=OK '+JSON.serialize(l)+'\n';}catch(Exception e){o+='ow4.listsobjstrict.g-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
