User picked = [SELECT Id FROM User WHERE LastName = 'LarkStandard' LIMIT 1];
Case sampleCase = new Case(Subject='Lark synthetic case');
insert sampleCase;
Lead sampleLead = new Lead(LastName='Lark', Company='G4 synthetic lead');
insert sampleLead;
String selectBits = 'SELECT RecordId, HasReadAccess, HasEditAccess FROM UserRecordAccess';
for (Id recordKey : new List<Id>{sampleCase.Id, sampleLead.Id}) {
    String label = recordKey == sampleCase.Id ? 'Case' : 'Lead';
    List<UserRecordAccess> bound = [SELECT RecordId, HasReadAccess, HasEditAccess FROM UserRecordAccess WHERE UserId = :picked.Id AND RecordId = :recordKey];
    System.debug('G4:' + label + ':static:' + bound.size() + (bound.isEmpty() ? '' : ':' + bound[0].HasReadAccess + '/' + bound[0].HasEditAccess));

    String queryText = selectBits + ' WHERE UserId = \'' + picked.Id + '\' AND RecordId = \'' + recordKey + '\'';
    List<UserRecordAccess> literal = Database.query(queryText);
    System.debug('G4:' + label + ':literal:' + literal.size() + (literal.isEmpty() ? '' : ':' + literal[0].HasReadAccess + '/' + literal[0].HasEditAccess));
    try {
        List<UserRecordAccess> mode = Database.query(queryText, AccessLevel.SYSTEM_MODE);
        System.debug('G4:' + label + ':system:' + mode.size() + (mode.isEmpty() ? '' : ':' + mode[0].HasReadAccess + '/' + mode[0].HasEditAccess));
    } catch (Exception error) {
        System.debug('G4:' + label + ':system:' + error.getTypeName());
    }
}
