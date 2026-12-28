String o = '';
try{Task c=(Task)JSON.deserialize('{"Owner":{}}', Task.class); o+='ow.Task.empty.d=OK '+JSON.serialize(c)+'\n'; try{ o+='ow.Task.empty.d.type='+String.valueOf(c.Owner.getSObjectType())+'\n'; }catch(Exception e2){o+='ow.Task.empty.d.type=EX '+e2.getTypeName()+': '+e2.getMessage()+'\n';}}catch(Exception e){o+='ow.Task.empty.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
