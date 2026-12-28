String o = '';
try{SObject c=(SObject)JSON.deserialize('{"attributes":{"type":"Case"},"Owner":{"Bogus":"x","attributes":{"type":"User"}}}', SObject.class); o+='ow4.sobj.u-bogus=OK '+JSON.serialize(c)+'\n'; try{ o+='ow4.sobj.u-bogus.type='+String.valueOf(((Case)c).Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow4.sobj.u-bogus.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow4.sobj.u-bogus=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
