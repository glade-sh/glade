Map<String,String> vals=new Map<String,String>(); String text='!!!!!!!!!!!!!!!';
try{Id x=text; vals.put('variable',String.valueOf(x));}catch(Exception e){vals.put('variable',e.getTypeName()+'|'+e.getMessage());}
try{Id x='!!!!!!!!!!!!!!!';vals.put('literal',String.valueOf(x));}catch(Exception e){vals.put('literal',e.getTypeName()+'|'+e.getMessage());}
try{Id x='###############';vals.put('hash',String.valueOf(x));}catch(Exception e){vals.put('hash',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G2P|'+JSON.serialize(vals));
