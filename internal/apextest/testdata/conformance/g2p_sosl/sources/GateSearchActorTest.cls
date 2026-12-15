@IsTest private class GateSearchActorTest {
@IsTest static void R136(){
User original=[SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
            List<List<SObject>> outside = Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
            System.assertEquals(1,outside[0].size(),'outside-admin-control');
            System.assertEquals('Account',outside[0][0].get('QualifiedApiName'),'outside-admin-label');
User actor=original;
System.runAs(actor){Object r; try{

List<List<SObject>> groups = Search.query('FIND \'Account*\' IN ALL FIELDS RETURNING EntityDefinition (Label, DeveloperName, QualifiedApiName, NamespacePrefix) LIMIT 15');
List<List<String>> values = new List<List<String>>();
for (List<SObject> groupRows : groups) {
    List<String> names = new List<String>();
    for (SObject item : groupRows) {
        if (item.getSObjectType() == EntityDefinition.SObjectType) {
            List<String> parts = new List<String>();
            for (String field : new List<String>{'QualifiedApiName'}) {
                parts.add(String.valueOf(item.get(field)));
            }
            names.add(String.join(parts,'|'));
        } else {
            names.add(String.valueOf(item.getSObjectType()));
        }
    }

    values.add(names);
}
r = JSON.serialize(values);

}catch(Exception e){r='EXC|'+e.getTypeName()+'|'+e.getMessage();}
System.assert(false,'G2PACT|'+r+'|END');
}
}
@IsTest static void R137(){
User original=[SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
            List<List<SObject>> outside = Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
            System.assertEquals(1,outside[0].size(),'outside-admin-control');
            System.assertEquals('Account',outside[0][0].get('QualifiedApiName'),'outside-admin-label');
System.runAs(original){
                    List<List<SObject>> control=Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
                    System.assertEquals(1,control[0].size(),'inside-admin-control');
                    System.assertEquals('Account',control[0][0].get('QualifiedApiName'),'inside-admin-label');
                }
String uniqueName='GateSearchActorTestR137.'+String.valueOf(Datetime.now().getTime())+'@example.invalid';
                User actor=new User(ProfileId=UserInfo.getProfileId(),Alias='gateact',LastName='Gate',Email=uniqueName,Username=uniqueName,
                    TimeZoneSidKey='Europe/Paris',LocaleSidKey='en_US',LanguageLocaleKey='en_US',EmailEncodingKey='UTF-8');
                insert actor;
System.runAs(actor){Object r; try{

List<List<SObject>> groups = Search.query('FIND \'Account*\' IN ALL FIELDS RETURNING EntityDefinition (Label, DeveloperName, QualifiedApiName, NamespacePrefix) LIMIT 15');
List<List<String>> values = new List<List<String>>();
for (List<SObject> groupRows : groups) {
    List<String> names = new List<String>();
    for (SObject item : groupRows) {
        if (item.getSObjectType() == EntityDefinition.SObjectType) {
            List<String> parts = new List<String>();
            for (String field : new List<String>{'QualifiedApiName'}) {
                parts.add(String.valueOf(item.get(field)));
            }
            names.add(String.join(parts,'|'));
        } else {
            names.add(String.valueOf(item.getSObjectType()));
        }
    }

    values.add(names);
}
r = JSON.serialize(values);

}catch(Exception e){r='EXC|'+e.getTypeName()+'|'+e.getMessage();}
System.assert(false,'G2PACT|'+r+'|END');
}
}
@IsTest static void R138(){
User original=[SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
            List<List<SObject>> outside = Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
            System.assertEquals(1,outside[0].size(),'outside-admin-control');
            System.assertEquals('Account',outside[0][0].get('QualifiedApiName'),'outside-admin-label');
System.runAs(original){
                    List<List<SObject>> control=Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
                    System.assertEquals(1,control[0].size(),'inside-admin-control');
                    System.assertEquals('Account',control[0][0].get('QualifiedApiName'),'inside-admin-label');
                }
String uniqueName='GateSearchActorTestR138.'+String.valueOf(Datetime.now().getTime())+'@example.invalid';
                User actor=new User(ProfileId=UserInfo.getProfileId(),Alias='gateact',LastName='Gate',Email=uniqueName,Username=uniqueName,
                    TimeZoneSidKey='Europe/Paris',LocaleSidKey='fr_FR',LanguageLocaleKey='fr',EmailEncodingKey='UTF-8');
                insert actor;
System.runAs(actor){Object r; try{

List<List<SObject>> groups = Search.query('FIND \'Account*\' IN ALL FIELDS RETURNING EntityDefinition (Label, DeveloperName, QualifiedApiName, NamespacePrefix) LIMIT 15');
List<List<String>> values = new List<List<String>>();
for (List<SObject> groupRows : groups) {
    List<String> names = new List<String>();
    for (SObject item : groupRows) {
        if (item.getSObjectType() == EntityDefinition.SObjectType) {
            List<String> parts = new List<String>();
            for (String field : new List<String>{'QualifiedApiName'}) {
                parts.add(String.valueOf(item.get(field)));
            }
            names.add(String.join(parts,'|'));
        } else {
            names.add(String.valueOf(item.getSObjectType()));
        }
    }

    values.add(names);
}
r = JSON.serialize(values);

}catch(Exception e){r='EXC|'+e.getTypeName()+'|'+e.getMessage();}
System.assert(false,'G2PACT|'+r+'|END');
}
}
@IsTest static void R139(){
User original=[SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
            List<List<SObject>> outside = Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
            System.assertEquals(1,outside[0].size(),'outside-admin-control');
            System.assertEquals('Account',outside[0][0].get('QualifiedApiName'),'outside-admin-label');
System.runAs(original){
                    List<List<SObject>> control=Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
                    System.assertEquals(1,control[0].size(),'inside-admin-control');
                    System.assertEquals('Account',control[0][0].get('QualifiedApiName'),'inside-admin-label');
                }
String uniqueName='GateSearchActorTestR139.'+String.valueOf(Datetime.now().getTime())+'@example.invalid';
                User actor=new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,Alias='gateact',LastName='Gate',Email=uniqueName,Username=uniqueName,
                    TimeZoneSidKey='Europe/Paris',LocaleSidKey='en_US',LanguageLocaleKey='en_US',EmailEncodingKey='UTF-8');
                insert actor;
System.runAs(actor){Object r; try{

List<List<SObject>> groups = Search.query('FIND \'Account*\' IN ALL FIELDS RETURNING EntityDefinition (Label, DeveloperName, QualifiedApiName, NamespacePrefix) LIMIT 15');
List<List<String>> values = new List<List<String>>();
for (List<SObject> groupRows : groups) {
    List<String> names = new List<String>();
    for (SObject item : groupRows) {
        if (item.getSObjectType() == EntityDefinition.SObjectType) {
            List<String> parts = new List<String>();
            for (String field : new List<String>{'QualifiedApiName'}) {
                parts.add(String.valueOf(item.get(field)));
            }
            names.add(String.join(parts,'|'));
        } else {
            names.add(String.valueOf(item.getSObjectType()));
        }
    }

    values.add(names);
}
r = JSON.serialize(values);

}catch(Exception e){r='EXC|'+e.getTypeName()+'|'+e.getMessage();}
System.assert(false,'G2PACT|'+r+'|END');
}
}
@IsTest static void R140(){
User original=[SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
            List<List<SObject>> outside = Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
            System.assertEquals(1,outside[0].size(),'outside-admin-control');
            System.assertEquals('Account',outside[0][0].get('QualifiedApiName'),'outside-admin-label');
System.runAs(original){
                    List<List<SObject>> control=Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
                    System.assertEquals(1,control[0].size(),'inside-admin-control');
                    System.assertEquals('Account',control[0][0].get('QualifiedApiName'),'inside-admin-label');
                }
String uniqueName='GateSearchActorTestR140.'+String.valueOf(Datetime.now().getTime())+'@example.invalid';
                User actor=new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,Alias='gateact',LastName='Gate',Email=uniqueName,Username=uniqueName,
                    TimeZoneSidKey='Europe/Paris',LocaleSidKey='fr_FR',LanguageLocaleKey='fr',EmailEncodingKey='UTF-8');
                insert actor;
System.runAs(actor){Object r; try{

List<List<SObject>> groups = Search.query('FIND \'Account*\' IN ALL FIELDS RETURNING EntityDefinition (Label, DeveloperName, QualifiedApiName, NamespacePrefix) LIMIT 15');
List<List<String>> values = new List<List<String>>();
for (List<SObject> groupRows : groups) {
    List<String> names = new List<String>();
    for (SObject item : groupRows) {
        if (item.getSObjectType() == EntityDefinition.SObjectType) {
            List<String> parts = new List<String>();
            for (String field : new List<String>{'QualifiedApiName'}) {
                parts.add(String.valueOf(item.get(field)));
            }
            names.add(String.join(parts,'|'));
        } else {
            names.add(String.valueOf(item.getSObjectType()));
        }
    }

    values.add(names);
}
r = JSON.serialize(values);

}catch(Exception e){r='EXC|'+e.getTypeName()+'|'+e.getMessage();}
System.assert(false,'G2PACT|'+r+'|END');
}
}
}
