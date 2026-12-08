public class PIProbe {
    public static SObject blank(String objectName) {
        return Schema.getGlobalDescribe().get(objectName).newSObject();
    }
    public static List<SObject> accounts(String prefix, Integer count) {
        List<SObject> rows = new List<SObject>();
        for (Integer i = 0; i < count; i++) { rows.add(new Account(Name = prefix + i)); }
        return rows;
    }
    public static String observe(List<SObject> rows, String mode) {
        PIState.beforeSizes.clear();
        PIState.afterSizes.clear();
        Integer submitted = rows.size();
        Integer statements = Limits.getDmlStatements();
        Integer dmlRows = Limits.getDmlRows();
        List<Database.SaveResult> saves;
        try {
            if (mode == 'user') { saves = Database.insert(rows, false, AccessLevel.USER_MODE); }
            else if (mode == 'system') { saves = Database.insert(rows, false, AccessLevel.SYSTEM_MODE); }
            else { saves = Database.insert(rows, false); }
        } catch (Exception e) {
            return 'EXC ' + e.getTypeName() + ': ' + e.getMessage() + '|statements=' + (Limits.getDmlStatements() - statements) + '|rows=' + (Limits.getDmlRows() - dmlRows);
        }
        List<String> accountRows = new List<String>();
        List<String> otherRows = new List<String>();
        for (Integer i = 0; i < saves.size() && i < rows.size(); i++) {
            Database.SaveResult save = saves[i];
            String row = save.isSuccess() + ':' + (save.getId() != null) + ':' + (rows[i].Id == save.getId()) + ':' + (rows[i].Id != null);
            for (Database.Error failure : save.getErrors()) { row += ':' + failure.getStatusCode() + ':' + failure.getMessage(); }
            if (rows[i].getSObjectType() == Account.SObjectType) { accountRows.add(row); } else { otherRows.add(i + '=' + row); }
        }
        List<String> collapsed = new List<String>();
        Integer run = 0;
        for (Integer i = 0; i < accountRows.size(); i++) {
            run++;
            if (i + 1 == accountRows.size() || accountRows[i + 1] != accountRows[i]) { collapsed.add(run + 'x' + accountRows[i]); run = 0; }
        }
        return 'results=' + saves.size() + '/' + submitted + '|accounts=' + String.join(collapsed, ',') + '|others=' + String.join(otherRows, ',')
            + '|before=' + PIState.beforeSizes + '|after=' + PIState.afterSizes + '|list=' + rows.size()
            + '|statements=' + (Limits.getDmlStatements() - statements) + '|rows=' + (Limits.getDmlRows() - dmlRows);
    }
}