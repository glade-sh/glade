String o = '';
try{Case c=(Case)JSON.deserialize('{"Owner":{}}', Case.class); o+='ow.Case.empty.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.empty.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.empty.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.empty.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
