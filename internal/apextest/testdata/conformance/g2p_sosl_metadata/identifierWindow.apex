Map<String,Object> observations=new Map<String,Object>();
try { List<Object> fields=new List<Object>(); for(SObject rec:Search.query('FIND \'Cont*\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName,Id LIMIT 100)')[0]) fields.add(new List<Object>{rec.get('QualifiedApiName'),rec.get('Id')}); observations.put('hundred',fields); } catch(Exception err){ observations.put('hundred',err.getTypeName()+'|'+err.getMessage()); }
System.debug(JSON.serialize(observations));
