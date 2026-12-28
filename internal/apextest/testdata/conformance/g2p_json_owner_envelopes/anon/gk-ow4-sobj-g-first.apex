String o = '';
try{SObject c=(SObject)JSON.deserialize('{"attributes":{"type":"Case"},"Owner":{"FirstName":"Ada","attributes":{"type":"Group"}}}', SObject.class); o+='ow4.sobj.g-first=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.sobj.g-first.type='+String.valueOf(((Case)c).Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.sobj.g-first.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.sobj.g-first=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
