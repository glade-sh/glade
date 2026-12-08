@IsTest private class GateDmlV {
    static String outcome(SObject row) {
        Database.SaveResult result = Database.insert(row, false);
        if (result.isSuccess()) return 'SUCCESS';
        List<String> errors = new List<String>();
        for (Database.Error err : result.getErrors()) {
            errors.add(String.valueOf(err.getStatusCode()) + '[' + String.join(err.getFields(), ',') + ']');
        }
        return String.join(errors, '+');
    }
    @IsTest static void appointment() {
        Account parent = new Account(Name='Probe'); insert parent;
        System.assert(false, 'OBS|' + outcome(new ServiceAppointment(ParentRecordId=null)) + '|' + outcome(new ServiceAppointment(ParentRecordId=parent.Id)));
    }
    @IsTest static void waiting() {
        Database.SaveResult result = Database.insert(new MessagingSession(Status='Waiting'), false, AccessLevel.SYSTEM_MODE);
        List<String> faults = new List<String>();
        for (Database.Error err : result.getErrors()) {
            faults.add(String.valueOf(err.getStatusCode()) + '[' + String.join(err.getFields(), ',') + ']');
        }
        System.assert(false, 'OBS|' + (result.isSuccess() ? 'SUCCESS' : String.join(faults, '+')));
    }
    static String plan(Id parent, Boolean setParent, Boolean setName) {
        SObject row = Schema.getGlobalDescribe().get('WorkPlan').newSObject();
        try {
            if (setName) row.put('Name', 'Probe');
            if (setParent) row.put('ParentRecordId', parent);
            String result = outcome(row);
            if (result == 'SUCCESS') {
                Id key = (Id)row.get('Id');
                List<SObject> saved = Database.query('SELECT Name FROM WorkPlan WHERE Id = :key');
                return result + ':name=' + String.valueOf(saved[0].get('Name'));
            }
            return result;
        } catch (SObjectException e) { return e.getTypeName() + ':' + e.getMessage(); }
    }
    @IsTest static void plans() {
        WorkOrder parent = new WorkOrder(Subject='Probe'); insert parent;
        System.assert(false, 'OBS|' + plan(null,false,true) + '|' + plan(null,true,true) + '|' + plan(parent.Id,true,false) + '|' + plan(parent.Id,true,true));
    }
}
