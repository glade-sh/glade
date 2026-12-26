// The statement that saves, in a class of its own version.
public class WprSaveV66 {
    static String first(List<Database.SaveResult> results) {
        return results[0].isSuccess() ? 'saved' : results[0].getErrors()[0].getStatusCode() + ' ' + results[0].getErrors()[0].getMessage();
    }
    public static String run(String how, Contact record) {
        String r = 'saved';
        try {
            if (how == 'insert') {
                insert record;
            } else if (how == 'insert as user') {
                insert as user record;
            } else if (how == 'insert as system') {
                insert as system record;
            } else if (how == 'insert list') {
                insert new List<Contact>{ record };
            } else if (how == 'Database.insert(list, false)') {
                r = first(Database.insert(new List<Contact>{ record }, false));
            } else if (how == 'Database.insert(list, true)') {
                r = first(Database.insert(new List<Contact>{ record }, true));
            } else if (how == 'Database.insert user mode') {
                r = first(Database.insert(new List<Contact>{ record }, false, AccessLevel.USER_MODE));
            } else if (how == 'Database.insert system mode') {
                r = first(Database.insert(new List<Contact>{ record }, false, AccessLevel.SYSTEM_MODE));
            } else if (how == 'upsert') {
                upsert record;
            } else if (how == 'Database.upsert(list, false)') {
                Database.UpsertResult u = Database.upsert(new List<Contact>{ record }, false)[0];
                r = u.isSuccess() ? 'saved' : u.getErrors()[0].getStatusCode() + ' ' + u.getErrors()[0].getMessage();
            } else if (how == 'update') {
                update record;
            } else if (how == 'Database.update(list, false)') {
                r = first(Database.update(new List<Contact>{ record }, false));
            }
        } catch (Exception e) {
            r = e.getTypeName() + ' ' + e.getMessage();
        }
        return r;
    }
}
