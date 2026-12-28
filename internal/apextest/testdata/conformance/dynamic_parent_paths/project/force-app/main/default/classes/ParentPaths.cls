@IsTest private class ParentPaths {
    @IsTest static void projections() {
        List<String> answers = new List<String>();
        for (String selection : new List<String>{
            'What.Industry FROM Task',
            'Task.What.Industry FROM TaskRelation',
            'Task.What.Name, Task.What.Type, Task.Who.LastName FROM TaskRelation',
            'TaskRelation.Task.What.Industry FROM TaskRelation',
            'r.Task.What.AnnualRevenue FROM TaskRelation r',
            'Event.What.Industry FROM EventRelation',
            'Event.What.Name FROM EventRelation',
            'TimeSheetEntry.ReferenceRecord.StartTime FROM TimeSheetEntryHistory',
            'TimeSheetEntry.ReferenceRecord.Name FROM TimeSheetEntryHistory',
            'Task.Account.Industry FROM TaskRelation',
            'Id,(SELECT Task.What.Industry FROM TaskRelations) FROM Task',
            'Id,(SELECT Task.What.Name FROM TaskRelations) FROM Task'
        }) {
            try {
                Database.query('SELECT '+selection+' WHERE Id = null');
                answers.add('ok');
            } catch (Exception e) {
                answers.add(e.getTypeName()+' '+e.getMessage().substringBefore('. If'));
            }
        }
        System.assert(false,'OBS|'+String.join(answers,' / '));
    }
}
