String o = '';
try{SObject c=(SObject)JSON.deserialize('{"attributes":{"type":"Case"},"Owner":{"Name":"Synthetic","Bogus":"x","attributes":{"type":"Group"}}}', SObject.class); o+='ow4.sobj.g-name-extra=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.sobj.g-name-extra.type='+String.valueOf(((Case)c).Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.sobj.g-name-extra.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.sobj.g-name-extra=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
