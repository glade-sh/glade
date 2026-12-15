@IsTest
private class U0083RejectionTest {
    @IsTest static void acceptInsert() { observe('insert', false); }
    @IsTest static void rejectInsert() { observe('insert', true); }
    @IsTest static void acceptUpdate() { observe('update', false); }
    @IsTest static void rejectUpdate() { observe('update', true); }
    @IsTest static void acceptUpsertNew() { observe('upsert-new', false); }
    @IsTest static void rejectUpsertNew() { observe('upsert-new', true); }
    @IsTest static void acceptUpsertExisting() { observe('upsert-existing', false); }
    @IsTest static void rejectUpsertExisting() { observe('upsert-existing', true); }

    private static void observe(String route, Boolean reject) {
        String name = 'U0083 send ' + (reject ? 'Reject ' : 'Accept ') + route;
        String seed = 'U0083 seed ' + route;
        String queueMarker = 'U0083 queue ' + name;
        String immediateMarker = 'U0083 Immediately ' + name;
        String afterCommitMarker = 'U0083 AfterCommit ' + name;
        String taskSubject = 'Email: ' + name;
        Account parent = new Account(Name = seed, Description = UserInfo.getUserEmail());
        if (route == 'update' || route == 'upsert-existing') {
            insert parent;
        }
        parent.Name = name;
        Map<String, Object> obs = new Map<String, Object>();
        List<Database.Error> errors = new List<Database.Error>();
        Test.startTest();
        try {
            if (route == 'insert') {
                Database.SaveResult saved = Database.insert(parent, false);
                obs.put('success', saved.isSuccess());
                errors = saved.getErrors();
            } else if (route == 'update') {
                Database.SaveResult saved = Database.update(parent, false);
                obs.put('success', saved.isSuccess());
                errors = saved.getErrors();
            } else {
                Database.UpsertResult saved = Database.upsert(parent, false);
                obs.put('success', saved.isSuccess());
                errors = saved.getErrors();
            }
        } catch (Exception err) {
            obs.put('exception', err.getTypeName());
            obs.put('markerError', err.getMessage().contains('U0083 rejected EmailMessage'));
        }
        if (!errors.isEmpty()) {
            obs.put('status', String.valueOf(errors[0].getStatusCode()));
            obs.put('markerError', errors[0].getMessage().contains('U0083 rejected EmailMessage'));
        }
        obs.put('triggerRows', U0083Observer.triggerRows);
        obs.put('linkedRows', U0083Observer.linkedRows);
        obs.put('visibleTasks', U0083Observer.visibleTasks);
        obs.put('seed', [SELECT COUNT() FROM Account WHERE Name = :seed]);
        obs.put('parent', [SELECT COUNT() FROM Account WHERE Name = :name]);
        obs.put('email', [SELECT COUNT() FROM EmailMessage WHERE Subject = :name]);
        obs.put('task', [SELECT COUNT() FROM Task WHERE Subject = :taskSubject]);
        Test.getEventBus().deliver();
        obs.put('immediateDelivery', [SELECT COUNT() FROM Account WHERE Name = :immediateMarker]);
        obs.put('afterCommitDelivery', [SELECT COUNT() FROM Account WHERE Name = :afterCommitMarker]);
        Test.stopTest();
        obs.put('queue', [SELECT COUNT() FROM Account WHERE Name = :queueMarker]);
        obs.put('immediate', [SELECT COUNT() FROM Account WHERE Name = :immediateMarker]);
        obs.put('afterCommit', [SELECT COUNT() FROM Account WHERE Name = :afterCommitMarker]);
        System.assert(false, 'U0083|' + JSON.serialize(obs));
    }
}
