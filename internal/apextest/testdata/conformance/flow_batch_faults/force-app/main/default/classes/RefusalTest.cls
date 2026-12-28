@IsTest private class RefusalTest {
    static void save(List<String> values, Boolean atomic) {
        List<Contact> people = new List<Contact>();
        for (String word : values) people.add(new Contact(LastName='person'));
        insert people;
        for (Integer i=0; i<people.size(); i++) people[i].Department = values[i];
        String report = '';
        try {
            for (Database.SaveResult sr : Database.update(people, atomic)) {
                if (sr.isSuccess()) report += ' ok';
                else report += ' ' + sr.getErrors()[0].getStatusCode() + '/' + sr.getErrors()[0].getMessage();
            }
        } catch (DmlException e) {
            for (Integer i=0; i<e.getNumDml(); i++) report += ' ' + e.getDmlIndex(i) + '/' + e.getDmlStatusCode(i);
        }
        System.assert(false, 'ROWS\nupdate: results' + report + ' kept ' + [SELECT count() FROM Contact WHERE Department='keep']
            + ' refused ' + [SELECT count() FROM Contact WHERE Department='refuse']);
    }
    @IsTest static void control() { save(new List<String>{'keep',null}, false); }
    @IsTest static void one() { save(new List<String>{'refuse','keep'}, false); }
    @IsTest static void two() { save(new List<String>{'refuse','keep','refuse'}, false); }
    @IsTest static void three() { save(new List<String>{'refuse','refuse','refuse','keep'}, false); }
    @IsTest static void noneKept() { save(new List<String>{'refuse','refuse','refuse','refuse'}, false); }
    @IsTest static void atomicSave() { save(new List<String>{'refuse','keep','refuse','refuse'}, true); }
}
