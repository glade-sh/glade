Map<String,String> vals = new Map<String,String>();
{ String q='SELECT FIELDS(STANDARD) FROM Account WHERE Id = null LIMIT 1'; try { List<SObject> result=Database.query(q); vals.put('std','ok|'+result.size()); } catch(Exception e) { vals.put('std',e.getTypeName()+'|'+e.getMessage()); } }
{ String q='SELECT Id FROM Account WHERE Id = null LIMIT 1'; try { List<SObject> result=Database.query(q); vals.put('plain','ok|'+result.size()); } catch(Exception e) { vals.put('plain',e.getTypeName()+'|'+e.getMessage()); } }
System.assert(false, 'G2P|' + JSON.serialize(vals));
