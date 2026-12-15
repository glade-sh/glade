@IsTest private class GateSoslTest {
    @IsTest static void R083() {
Object r;
try {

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

} catch (Exception e) {r='EXC|' + e.getTypeName() + '|' + e.getMessage();}
System.assert(false, 'G2PSOSL|' + r + '|END');
    }
    @IsTest static void R084() {
Object r;
try {
Test.setFixedSearchResults(new List<Id>());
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

} catch (Exception e) {r='EXC|' + e.getTypeName() + '|' + e.getMessage();}
System.assert(false, 'G2PSOSL|' + r + '|END');
    }
    @IsTest static void R085() {
Object r;
try {
Account gate = new Account(Name='Gate'); insert gate; Test.setFixedSearchResults(new List<Id>{gate.Id});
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

} catch (Exception e) {r='EXC|' + e.getTypeName() + '|' + e.getMessage();}
System.assert(false, 'G2PSOSL|' + r + '|END');
    }
    @IsTest static void R086() {
        Id profile = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1].Id;
        String uniqueName = 'GateSoslTestR086.' + String.valueOf(Datetime.now().getTime()) + '@example.invalid';
        User actor = new User(ProfileId=profile, Alias='gatefr', LastName='Gate', Email=uniqueName,
            Username=uniqueName, TimeZoneSidKey='Europe/Paris', LocaleSidKey='fr_FR', LanguageLocaleKey='fr', EmailEncodingKey='UTF-8');
        insert actor;
        System.runAs(actor) {
Object r;
try {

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
    names.sort();
    values.add(names);
}
r = JSON.serialize(values);

} catch (Exception e) {r='EXC|' + e.getTypeName() + '|' + e.getMessage();}
System.assert(false, 'G2PSOSL|' + r + '|END');
        }
    }
    @IsTest static void R087() {
        Id profile = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1].Id;
        String uniqueName = 'GateSoslTestR087.' + String.valueOf(Datetime.now().getTime()) + '@example.invalid';
        User actor = new User(ProfileId=profile, Alias='gatefr', LastName='Gate', Email=uniqueName,
            Username=uniqueName, TimeZoneSidKey='Europe/Paris', LocaleSidKey='fr_FR', LanguageLocaleKey='fr', EmailEncodingKey='UTF-8');
        insert actor;
        System.runAs(actor) {
Object r;
try {

List<List<SObject>> groups = Search.query('FIND \'pro*\' IN ALL FIELDS RETURNING EntityDefinition (Label, DeveloperName, QualifiedApiName, NamespacePrefix) LIMIT 15');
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
    names.sort();
    values.add(names);
}
r = JSON.serialize(values);

} catch (Exception e) {r='EXC|' + e.getTypeName() + '|' + e.getMessage();}
System.assert(false, 'G2PSOSL|' + r + '|END');
        }
    }
    @IsTest static void R088() {
        Id profile = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1].Id;
        String uniqueName = 'GateSoslTestR088.' + String.valueOf(Datetime.now().getTime()) + '@example.invalid';
        User actor = new User(ProfileId=profile, Alias='gatefr', LastName='Gate', Email=uniqueName,
            Username=uniqueName, TimeZoneSidKey='Europe/Paris', LocaleSidKey='fr_FR', LanguageLocaleKey='fr', EmailEncodingKey='UTF-8');
        insert actor;
        System.runAs(actor) {
Object r;
try {

List<List<SObject>> groups = Search.query('FIND \'GateNoSuchLabel\' IN ALL FIELDS RETURNING EntityDefinition (Label, DeveloperName, QualifiedApiName, NamespacePrefix) LIMIT 15');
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
    names.sort();
    values.add(names);
}
r = JSON.serialize(values);

} catch (Exception e) {r='EXC|' + e.getTypeName() + '|' + e.getMessage();}
System.assert(false, 'G2PSOSL|' + r + '|END');
        }
    }
}
