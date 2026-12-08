public without sharing class G2Recorder {
    public static void record(String note, String stage) {
        List<String> tags = note.split(':');
        String principal = UserInfo.getUserType() == 'AutomatedProcess' ? 'AP' :
            String.valueOf(UserInfo.getUserId()) == tags[2] ? 'publisher' : 'other';
        List<String> values = new List<String>{principal};
        try {
            insert as user new G2Probe__c(Name = 'plain');
            values.add('ok');
        } catch (Exception e) { values.add(e.getTypeName()); }
        try {
            insert as user new G2Probe__c(Name = 'extra', Val__c = 'v');
            values.add('ok');
        } catch (Exception e) { values.add(e.getTypeName()); }
        Database.insert(new Account(Name = tags[1] + '-' + stage, Description = String.join(values, '/')), AccessLevel.SYSTEM_MODE);
    }
    public static String read(String tag) {
        String pattern = tag + '-%';
        List<String> stages = new List<String>();
        for (Account a : [SELECT Name, Description FROM Account WHERE Name LIKE :pattern WITH SYSTEM_MODE ORDER BY Name]) {
            stages.add(a.Name.substring(tag.length() + 1) + '=' + a.Description);
        }
        return String.join(stages, ',');
    }
    public static void publish(String which, String tag) {
        System.assert(EventBus.publish(new G2Event__e(Note__c = which + ':' + tag + ':' + UserInfo.getUserId())).isSuccess());
    }
}
