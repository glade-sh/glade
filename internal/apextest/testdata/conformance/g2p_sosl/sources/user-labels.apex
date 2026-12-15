@IsTest static void $ID(){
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
                System.assertEquals('$LANGUAGE',actor.LanguageLocaleKey,'fixture language');
                System.assertEquals('$LOCALE',actor.LocaleSidKey,'fixture locale');
                System.assertEquals('$PROFILE',actor.Profile.Name,'fixture profile');
System.runAs(actor) { Object r; try {
$SOURCE
} catch(Exception e) {r='EXC|'+e.getTypeName()+'|'+e.getMessage();}
System.assert(false,'G2PACT|'+r+'|END');
}
}
