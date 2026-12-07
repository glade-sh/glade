@IsTest private class VersionProbeb691cf051dc3 {
    @IsTest static void probe() {
Map<String,Object> o=new Map<String,Object>();
try { Database.insert(new List<Contact>{new Contact(LastName='One'),new Contact(LastName='Two'),new Contact()},true); o.put('D1','success'); } catch(Exception e) { o.put('D1',e.getTypeName()+'|'+e.getMessage()); }
try { Database.insert(new List<Opportunity>{new Opportunity(Name='One',StageName='Prospecting',CloseDate=Date.today()),new Opportunity(Name='Two',StageName='Prospecting',CloseDate=Date.today()),new Opportunity(StageName='Prospecting',CloseDate=Date.today())},true); o.put('D2','success'); } catch(Exception e) { o.put('D2',e.getTypeName()+'|'+e.getMessage()); }
try { Database.insert(new List<Contact>{new Contact(LastName='One'),new Contact(LastName='Two'),new Contact()},true,AccessLevel.USER_MODE); o.put('D4','success'); } catch(Exception e) { o.put('D4',e.getTypeName()+'|'+e.getMessage()); }
try { Database.insert(new List<Opportunity>{new Opportunity(Name='One',StageName='Prospecting',CloseDate=Date.today()),new Opportunity(Name='Two',StageName='Prospecting',CloseDate=Date.today()),new Opportunity(StageName='Prospecting',CloseDate=Date.today())},true,AccessLevel.USER_MODE); o.put('D5','success'); } catch(Exception e) { o.put('D5',e.getTypeName()+'|'+e.getMessage()); }
List<Database.SaveResult> partial=Database.insert(new List<Account>{new Account()},false); o.put('D3',new Map<String,Object>{'success'=>partial[0].isSuccess(),'status'=>String.valueOf(partial[0].getErrors()[0].getStatusCode())});
try { Account a=(Account)JSON.deserialize('{"Contacts":{"totalSize":1,"done":true,"records":[{"attributes":{"type":"Contact"},"LastName":"Able"}]}}',Account.class); Map<String,Object> fields=a.getPopulatedFieldsAsMap(); String v=JSON.serialize(fields); o.put('J1',new Map<String,Object>{'list'=>fields.get('Contacts') instanceof List<SObject>,'serialized'=>v}); try { Account b=(Account)JSON.deserialize(v,Account.class); o.put('J1roundtrip',JSON.serialize(b)); } catch(Exception e){o.put('J1roundtrip',e.getTypeName()+'|'+e.getMessage());} } catch(Exception e){o.put('J1',e.getTypeName()+'|'+e.getMessage());}
try { Account a=(Account)JSON.deserialize('{"Contacts":[{"attributes":{"type":"Contact"},"LastName":"Able"}]}',Account.class); o.put('J2','success'); } catch(Exception e) { o.put('J2',e.getTypeName()+'|'+e.getMessage()); }
for (SObject eventRecord : new List<SObject>{new RoadEventNow__e(),new RoadEventLater__e()}) { List<Database.SaveResult> r=EventBus.publish(new List<SObject>{eventRecord}); Database.SaveResult sr=r[0]; o.put(eventRecord instanceof RoadEventNow__e ? 'E1' : 'E2',new Map<String,Object>{'success'=>sr.isSuccess(),'errors'=>sr.getErrors().size(),'status'=>sr.getErrors().isEmpty() ? null : String.valueOf(sr.getErrors()[0].getStatusCode())}); }
System.debug('OBS|'+JSON.serialize(o));

    }
}
