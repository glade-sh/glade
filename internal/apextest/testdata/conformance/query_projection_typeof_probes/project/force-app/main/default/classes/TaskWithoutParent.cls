@IsTest(SeeAllData=false)
private without sharing class TaskWithoutParent {
    @IsTest static void inspectResult() {
        Task t = new Task(Subject = 'No parent');
        insert as system t;
        String result;
        try {
            List<SObject> rows = Database.query('SELECT Id, TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id = :t WITH SYSTEM_MODE');
            result = 'rows=' + rows.size();
        } catch (QueryException e) {
            result = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assertEquals('System.QueryException: Invalid bind expression type of Task for column of type Id', result);
    }
}
