@IsTest private class VersionProbe66fc57dbdabb {
    @IsTest static void probe() {
Map<String,Object> result = new Map<String,Object>();
Map<String,Schema.SObjectType> described = Schema.getGlobalDescribe();
for (String name : new List<String>{'Entitlement'}) {
 result.put(name+'.describe', described.containsKey(name));
 result.put(name+'.type', Type.forName('Schema.'+name) != null);
 try { Database.countQuery('SELECT COUNT() FROM '+name); result.put(name+'.query', true); }
 catch (Exception e) { result.put(name+'.query', e.getTypeName()); }
 if (described.containsKey(name)) {
  try { insert described.get(name).newSObject(); result.put(name+'.dml', 'inserted'); }
  catch (DmlException e) { result.put(name+'.dml', 'DmlException:'+e.getDmlStatusCode(0)); }
  catch (Exception e) { result.put(name+'.dml', e.getTypeName()); }
 } else { result.put(name+'.dml', 'absent'); }
}
System.debug(EncodingUtil.base64Encode(Blob.valueOf(String.valueOf('OBSERVED|capture|'+JSON.serialize(result)))));

    }
}
