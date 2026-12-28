String o = '';
try{Case c=(Case)JSON.deserializeStrict('{"Owner":{}}', Case.class); o+='ow.Case.empty.s=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Case.empty.s.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Case.empty.s.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Case.empty.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
