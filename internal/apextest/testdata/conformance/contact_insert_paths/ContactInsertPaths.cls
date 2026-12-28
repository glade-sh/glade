@IsTest private class ContactInsertPaths {
    static Contact make(String name, Boolean loaded) {
        Contact row = (Contact)Contact.SObjectType.newSObject(null,loaded);
        row.LastName = name;
        return row;
    }
    static String save(List<SObject> rows) {
        List<String> answers = new List<String>();
        for (Database.SaveResult result : Database.insert(rows,false)) {
            answers.add(result.isSuccess() ? 'OK' : String.valueOf(result.getErrors()[0].getStatusCode()));
        }
        return String.join(answers,';');
    }
    @IsTest static void defaultMode() {
        Contact loaded = make('Loaded',true);
        Contact copy = loaded.clone(false,true);
        copy.LastName = 'Copy';
        ApexPages.StandardSetController sc = new ApexPages.StandardSetController(new List<Contact>{make('Controller',true),make('Plain',false)});
        List<SObject> rows = new List<SObject>{make('Before',false),loaded,copy,sc.getRecords()[0],sc.getRecords()[1],new Contact(LastName='After')};
        System.assert(false,save(rows));
    }
}
