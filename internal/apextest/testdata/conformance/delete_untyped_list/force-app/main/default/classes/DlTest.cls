@IsTest
private class DlTest {
    static String err(Integer index, List<FnNode__c> all, String code, String message) {
        return 'index ' + index + ' (' + all[index].Name + ') ' + code + ' ' + message;
    }
    static void go(Boolean typed, String order, String way) {
        FnNode__c p = new FnNode__c(Name = 'p');
        insert p;
        List<FnNode__c> kids = new List<FnNode__c>();
        for (Integer i = 1; i <= (order == 'two' ? 2 : 200); i++) kids.add(new FnNode__c(Name = 'c' + i, Parent__c = p.Id));
        insert kids;
        List<FnNode__c> listed = new List<FnNode__c>();
        for (Integer i = 0; i < kids.size(); i++) {
            if (order == 'mid' && i == 100) listed.add(p);
            listed.add(kids[i]);
        }
        if (order != 'mid') listed.add(p);
        List<SObject> records = new List<SObject>();
        if (typed) records = (List<SObject>) listed;
        else for (FnNode__c one : listed) records.add(one);
        List<String> notes = new List<String>();
        FnState.log.clear();
        Integer queries = Limits.getQueries(), statements = Limits.getDmlStatements(), charged = Limits.getDmlRows();
        try {
            if (way == 'statement') {
                delete records;
                notes.add('no error');
            } else {
                Integer ok = 0;
                List<Database.DeleteResult> results = Database.delete(records, way == 'atomic');
                for (Integer i = 0; i < results.size(); i++) {
                    if (results[i].isSuccess()) { ok++; continue; }
                    Database.Error e = results[i].getErrors()[0];
                    notes.add(err(i, listed, e.getStatusCode().name(), e.getMessage() + ' ' + e.getFields()));
                }
                if (notes.isEmpty()) notes.add('ok x' + ok);
                else notes.add(0, 'ok x' + ok);
            }
        } catch (DmlException e) {
            notes.add('caught ' + err(e.getDmlIndex(0), listed, e.getDmlType(0).name(), e.getDmlMessage(0)));
        }
        String used = 'queries=' + (Limits.getQueries() - queries) + ' statements=' + (Limits.getDmlStatements() - statements) + ' rows=' + (Limits.getDmlRows() - charged);
        System.assert(false, 'OBS [' + String.join(notes, ' ; ') + '] left ' + [SELECT COUNT() FROM FnNode__c]
            + ', parent ' + ([SELECT COUNT() FROM FnNode__c WHERE Name = 'p'] == 1 ? 'left' : 'gone')
            + ', with parent field ' + [SELECT COUNT() FROM FnNode__c WHERE Parent__c != null]
            + ' ' + used + ' triggers ' + String.join(FnState.log, ','));
    }
    @IsTest static void typed_many_atomic() { go(true, 'many', 'atomic'); }
    @IsTest static void typed_many_partial() { go(true, 'many', 'partial'); }
    @IsTest static void typed_many_statement() { go(true, 'many', 'statement'); }
    @IsTest static void typed_mid_atomic() { go(true, 'mid', 'atomic'); }
    @IsTest static void typed_mid_partial() { go(true, 'mid', 'partial'); }
    @IsTest static void typed_mid_statement() { go(true, 'mid', 'statement'); }
    @IsTest static void typed_two_atomic() { go(true, 'two', 'atomic'); }
    @IsTest static void typed_two_partial() { go(true, 'two', 'partial'); }
    @IsTest static void typed_two_statement() { go(true, 'two', 'statement'); }
    @IsTest static void untyped_many_atomic() { go(false, 'many', 'atomic'); }
    @IsTest static void untyped_many_partial() { go(false, 'many', 'partial'); }
    @IsTest static void untyped_many_statement() { go(false, 'many', 'statement'); }
    @IsTest static void untyped_mid_atomic() { go(false, 'mid', 'atomic'); }
    @IsTest static void untyped_mid_partial() { go(false, 'mid', 'partial'); }
    @IsTest static void untyped_mid_statement() { go(false, 'mid', 'statement'); }
    @IsTest static void untyped_two_atomic() { go(false, 'two', 'atomic'); }
    @IsTest static void untyped_two_partial() { go(false, 'two', 'partial'); }
    @IsTest static void untyped_two_statement() { go(false, 'two', 'statement'); }
}
