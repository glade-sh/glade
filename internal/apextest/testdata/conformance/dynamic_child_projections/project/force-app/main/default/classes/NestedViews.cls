@IsTest private class NestedViews {
    @IsTest static void projections() {
        List<String> answers = new List<String>();
        for (String selection : new List<String>{
            'What.Industry FROM Task',
            'Id,(SELECT What.Industry FROM Tasks) FROM Account',
            'Id,(SELECT What.Name, What.Type, Who.LastName FROM Tasks) FROM Account',
            'Id,(SELECT TYPEOF What WHEN Account THEN Industry END FROM Tasks) FROM Account',
            'Id,(SELECT Id FROM Contacts),(SELECT What.Industry FROM Events) FROM Account',
            'Id,(SELECT What.AnnualRevenue FROM Tasks) FROM Contact',
            'Id,(SELECT Account.Industry FROM Contacts) FROM Account'
        }) {
            try {
                List<SObject> rows = Database.query('SELECT '+selection+' WHERE Id = null');
                answers.add('ok');
            } catch (Exception e) {
                answers.add(e.getTypeName()+' '+e.getMessage().substringBefore('. If'));
            }
        }
        System.assert(false,'OBS|'+String.join(answers,' / '));
    }
}
