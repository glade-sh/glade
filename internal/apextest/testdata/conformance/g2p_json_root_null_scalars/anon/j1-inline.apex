String o = '';
try{Object x=JSON.deserialize('null', Date.class); o+='dn.des=OK '+x+'\n';}catch(Exception e){o+='dn.des=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('null', Date.class); o+='dn.str=OK '+x+'\n';}catch(Exception e){o+='dn.str=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('"null"', Date.class); o+='dn.quoted=OK '+x+'\n';}catch(Exception e){o+='dn.quoted=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('"null"', Date.class); o+='dn.quotedstr=OK '+x+'\n';}catch(Exception e){o+='dn.quotedstr=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('"2026-11-03"', Date.class); o+='dn.valid=OK '+x+'\n';}catch(Exception e){o+='dn.valid=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('"2026-11-03"', Date.class); o+='dn.validstr=OK '+x+'\n';}catch(Exception e){o+='dn.validstr=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('null', Datetime.class); o+='dn.dt=OK '+x+'\n';}catch(Exception e){o+='dn.dt=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('null', Datetime.class); o+='dn.dtstr=OK '+x+'\n';}catch(Exception e){o+='dn.dtstr=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('null', Integer.class); o+='dn.int=OK '+x+'\n';}catch(Exception e){o+='dn.int=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('null', String.class); o+='dn.string=OK '+x+'\n';}catch(Exception e){o+='dn.string=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('null', Time.class); o+='dn.time=OK '+x+'\n';}catch(Exception e){o+='dn.time=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize(' null ', Date.class); o+='dn.ws=OK '+x+'\n';}catch(Exception e){o+='dn.ws=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\nnull', Date.class); o+='dn.nl=OK '+x+'\n';}catch(Exception e){o+='dn.nl=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('[null]', List<Date>.class); o+='dn.list=OK '+x+'\n';}catch(Exception e){o+='dn.list=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('{"k":null}', Map<String,Date>.class); o+='dn.map=OK '+x+'\n';}catch(Exception e){o+='dn.map=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Contact c=(Contact)JSON.deserialize('{"Birthdate":null}', Contact.class); o+='dn.contact=OK '+JSON.serialize(c)+'\n';}catch(Exception e){o+='dn.contact=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
