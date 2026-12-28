String o = '';
try{Object x=JSON.deserialize('[1]', Address.class); o+='ad.arr.d=OK '+x+'\n';}catch(Exception e){o+='ad.arr.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('[1]', Address.class); o+='ad.arr.s=OK '+x+'\n';}catch(Exception e){o+='ad.arr.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('"s"', Address.class); o+='ad.str.d=OK '+x+'\n';}catch(Exception e){o+='ad.str.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('"s"', Address.class); o+='ad.str.s=OK '+x+'\n';}catch(Exception e){o+='ad.str.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('1', Address.class); o+='ad.num.d=OK '+x+'\n';}catch(Exception e){o+='ad.num.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('1', Address.class); o+='ad.num.s=OK '+x+'\n';}catch(Exception e){o+='ad.num.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('true', Address.class); o+='ad.true.d=OK '+x+'\n';}catch(Exception e){o+='ad.true.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('true', Address.class); o+='ad.true.s=OK '+x+'\n';}catch(Exception e){o+='ad.true.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('null', Address.class); o+='ad.null.d=OK '+x+'\n';}catch(Exception e){o+='ad.null.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('null', Address.class); o+='ad.null.s=OK '+x+'\n';}catch(Exception e){o+='ad.null.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('{"city":"A"}', Address.class); o+='ad.objok.d=OK '+x+'\n';}catch(Exception e){o+='ad.objok.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('{"city":"A"}', Address.class); o+='ad.objok.s=OK '+x+'\n';}catch(Exception e){o+='ad.objok.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('[]', Address.class); o+='ad.emptyarr.d=OK '+x+'\n';}catch(Exception e){o+='ad.emptyarr.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('[]', Address.class); o+='ad.emptyarr.s=OK '+x+'\n';}catch(Exception e){o+='ad.emptyarr.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('[[1]]', Address.class); o+='ad.nested.d=OK '+x+'\n';}catch(Exception e){o+='ad.nested.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('[[1]]', Address.class); o+='ad.nested.s=OK '+x+'\n';}catch(Exception e){o+='ad.nested.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize(' [1]', Address.class); o+='ad.sp.d=OK '+x+'\n';}catch(Exception e){o+='ad.sp.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict(' [1]', Address.class); o+='ad.sp.s=OK '+x+'\n';}catch(Exception e){o+='ad.sp.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\t[1]', Address.class); o+='ad.tab.d=OK '+x+'\n';}catch(Exception e){o+='ad.tab.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\t[1]', Address.class); o+='ad.tab.s=OK '+x+'\n';}catch(Exception e){o+='ad.tab.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\n[1]', Address.class); o+='ad.lf.d=OK '+x+'\n';}catch(Exception e){o+='ad.lf.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\n[1]', Address.class); o+='ad.lf.s=OK '+x+'\n';}catch(Exception e){o+='ad.lf.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\r[1]', Address.class); o+='ad.cr.d=OK '+x+'\n';}catch(Exception e){o+='ad.cr.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\r[1]', Address.class); o+='ad.cr.s=OK '+x+'\n';}catch(Exception e){o+='ad.cr.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\r\n[1]', Address.class); o+='ad.crlf.d=OK '+x+'\n';}catch(Exception e){o+='ad.crlf.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\r\n[1]', Address.class); o+='ad.crlf.s=OK '+x+'\n';}catch(Exception e){o+='ad.crlf.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('  \n  [1]', Address.class); o+='ad.sp2lf.d=OK '+x+'\n';}catch(Exception e){o+='ad.sp2lf.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('  \n  [1]', Address.class); o+='ad.sp2lf.s=OK '+x+'\n';}catch(Exception e){o+='ad.sp2lf.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\n\n[1]', Address.class); o+='ad.lflf.d=OK '+x+'\n';}catch(Exception e){o+='ad.lflf.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\n\n[1]', Address.class); o+='ad.lflf.s=OK '+x+'\n';}catch(Exception e){o+='ad.lflf.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\n"s"', Address.class); o+='ad.lfstr.d=OK '+x+'\n';}catch(Exception e){o+='ad.lfstr.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\n"s"', Address.class); o+='ad.lfstr.s=OK '+x+'\n';}catch(Exception e){o+='ad.lfstr.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize(' "s"', Address.class); o+='ad.spstr.d=OK '+x+'\n';}catch(Exception e){o+='ad.spstr.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict(' "s"', Address.class); o+='ad.spstr.s=OK '+x+'\n';}catch(Exception e){o+='ad.spstr.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserialize('\t1', Address.class); o+='ad.tabnum.d=OK '+x+'\n';}catch(Exception e){o+='ad.tabnum.d=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
try{Object x=JSON.deserializeStrict('\t1', Address.class); o+='ad.tabnum.s=OK '+x+'\n';}catch(Exception e){o+='ad.tabnum.s=EX '+e.getTypeName()+': '+e.getMessage()+'\n';}
System.assert(false, 'R|' + o);
