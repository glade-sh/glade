@IsTest private class GateSearchUserTest {
@IsTest static void R141(){
User original=[SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
            List<List<SObject>> outside = Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
            System.assertEquals(1,outside[0].size(),'outside-admin-control');
            System.assertEquals('Account',outside[0][0].get('QualifiedApiName'),'outside-admin-label');
System.runAs(original) {
                    List<List<SObject>> control=Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
                    System.assertEquals(1,control[0].size(),'inside-admin-control');
                    System.assertEquals('Account',control[0][0].get('QualifiedApiName'),'inside-admin-label');
                }
                User actor=[SELECT Id,LanguageLocaleKey,LocaleSidKey,Profile.Name FROM User WHERE LastName='GatePersistentSearchActor' AND IsActive=true LIMIT 1];
                System.assertEquals('fr',actor.LanguageLocaleKey,'fixture language');
                System.assertEquals('fr_FR',actor.LocaleSidKey,'fixture locale');
                System.assertEquals('Standard User',actor.Profile.Name,'fixture profile');
System.runAs(actor){Object r; try{

List<List<SObject>> groups = Search.query('FIND \'acc*\' IN ALL FIELDS RETURNING EntityDefinition (Label, DeveloperName, QualifiedApiName, NamespacePrefix) LIMIT 15');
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
@IsTest static void R142(){
User original=[SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
            List<List<SObject>> outside = Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
            System.assertEquals(1,outside[0].size(),'outside-admin-control');
            System.assertEquals('Account',outside[0][0].get('QualifiedApiName'),'outside-admin-label');
System.runAs(original) {
                    List<List<SObject>> control=Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
                    System.assertEquals(1,control[0].size(),'inside-admin-control');
                    System.assertEquals('Account',control[0][0].get('QualifiedApiName'),'inside-admin-label');
                }
                User actor=[SELECT Id,LanguageLocaleKey,LocaleSidKey,Profile.Name FROM User WHERE LastName='GatePersistentSearchActor' AND IsActive=true LIMIT 1];
                System.assertEquals('fr',actor.LanguageLocaleKey,'fixture language');
                System.assertEquals('fr_FR',actor.LocaleSidKey,'fixture locale');
                System.assertEquals('Standard User',actor.Profile.Name,'fixture profile');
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
@IsTest static void R143(){
User original=[SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
            List<List<SObject>> outside = Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
            System.assertEquals(1,outside[0].size(),'outside-admin-control');
            System.assertEquals('Account',outside[0][0].get('QualifiedApiName'),'outside-admin-label');
System.runAs(original) {
                    List<List<SObject>> control=Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
                    System.assertEquals(1,control[0].size(),'inside-admin-control');
                    System.assertEquals('Account',control[0][0].get('QualifiedApiName'),'inside-admin-label');
                }
                User actor=[SELECT Id,LanguageLocaleKey,LocaleSidKey,Profile.Name FROM User WHERE LastName='GatePersistentSearchActor' AND IsActive=true LIMIT 1];
                System.assertEquals('fr',actor.LanguageLocaleKey,'fixture language');
                System.assertEquals('fr_FR',actor.LocaleSidKey,'fixture locale');
                System.assertEquals('Standard User',actor.Profile.Name,'fixture profile');
System.runAs(actor){Object r; try{

List<List<SObject>> groups = Search.query('FIND \'Cont*\' IN ALL FIELDS RETURNING EntityDefinition (Label, DeveloperName, QualifiedApiName, NamespacePrefix) LIMIT 15');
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
@IsTest static void R144(){
User original=[SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
            List<List<SObject>> outside = Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
            System.assertEquals(1,outside[0].size(),'outside-admin-control');
            System.assertEquals('Account',outside[0][0].get('QualifiedApiName'),'outside-admin-label');
System.runAs(original) {
                    List<List<SObject>> control=Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
                    System.assertEquals(1,control[0].size(),'inside-admin-control');
                    System.assertEquals('Account',control[0][0].get('QualifiedApiName'),'inside-admin-label');
                }
                User actor=[SELECT Id,LanguageLocaleKey,LocaleSidKey,Profile.Name FROM User WHERE LastName='GatePersistentSearchActor' AND IsActive=true LIMIT 1];
                System.assertEquals('fr',actor.LanguageLocaleKey,'fixture language');
                System.assertEquals('fr_FR',actor.LocaleSidKey,'fixture locale');
                System.assertEquals('Standard User',actor.Profile.Name,'fixture profile');
System.runAs(actor){Object r; try{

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

    values.add(names);
}
r = JSON.serialize(values);

}catch(Exception e){r='EXC|'+e.getTypeName()+'|'+e.getMessage();}
System.assert(false,'G2PACT|'+r+'|END');
}
}
@IsTest static void R145(){
User original=[SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
            List<List<SObject>> outside = Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
            System.assertEquals(1,outside[0].size(),'outside-admin-control');
            System.assertEquals('Account',outside[0][0].get('QualifiedApiName'),'outside-admin-label');
System.runAs(original) {
                    List<List<SObject>> control=Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
                    System.assertEquals(1,control[0].size(),'inside-admin-control');
                    System.assertEquals('Account',control[0][0].get('QualifiedApiName'),'inside-admin-label');
                }
                User actor=[SELECT Id,LanguageLocaleKey,LocaleSidKey,Profile.Name FROM User WHERE LastName='GatePersistentSearchActor' AND IsActive=true LIMIT 1];
                System.assertEquals('fr',actor.LanguageLocaleKey,'fixture language');
                System.assertEquals('fr_FR',actor.LocaleSidKey,'fixture locale');
                System.assertEquals('Standard User',actor.Profile.Name,'fixture profile');
System.runAs(actor){Object r; try{

List<List<SObject>> groups = Search.query('FIND \'Quote*\' IN ALL FIELDS RETURNING EntityDefinition (Label, DeveloperName, QualifiedApiName, NamespacePrefix) LIMIT 15');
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
@IsTest static void R146(){
User original=[SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
            List<List<SObject>> outside = Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
            System.assertEquals(1,outside[0].size(),'outside-admin-control');
            System.assertEquals('Account',outside[0][0].get('QualifiedApiName'),'outside-admin-label');
System.runAs(original) {
                    List<List<SObject>> control=Search.query('FIND \'Account\' IN ALL FIELDS RETURNING EntityDefinition(QualifiedApiName) LIMIT 5');
                    System.assertEquals(1,control[0].size(),'inside-admin-control');
                    System.assertEquals('Account',control[0][0].get('QualifiedApiName'),'inside-admin-label');
                }
                User actor=[SELECT Id,LanguageLocaleKey,LocaleSidKey,Profile.Name FROM User WHERE LastName='GatePersistentSearchActor' AND IsActive=true LIMIT 1];
                System.assertEquals('fr',actor.LanguageLocaleKey,'fixture language');
                System.assertEquals('fr_FR',actor.LocaleSidKey,'fixture locale');
                System.assertEquals('Standard User',actor.Profile.Name,'fixture profile');
System.runAs(actor){Object r; try{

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

    values.add(names);
}
r = JSON.serialize(values);

}catch(Exception e){r='EXC|'+e.getTypeName()+'|'+e.getMessage();}
System.assert(false,'G2PACT|'+r+'|END');
}
}
}
