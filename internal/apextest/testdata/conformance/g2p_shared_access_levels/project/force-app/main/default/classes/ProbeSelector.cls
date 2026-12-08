public with sharing class ProbeSelector {
    public static Map<String,Object> observe(Id parentId, Id childId, Id otherId) {
        Map<String,Object> row = new Map<String,Object>();
        String fields = 'UserRecordAccess.HasReadAccess,UserRecordAccess.HasEditAccess,UserRecordAccess.HasDeleteAccess,UserRecordAccess.HasTransferAccess,UserRecordAccess.HasAllAccess,UserRecordAccess.MaxAccessLevel';
        for(String kind:new List<String>{'Account','Contact'}) {
            Id chosen = kind == 'Contact' ? childId : parentId;
            for(String mode:new List<String>{'',' WITH USER_MODE',' WITH SYSTEM_MODE'}) {
                String query = 'SELECT ' + fields + ' FROM ' + kind + ' WHERE Id = :chosen' + mode;
                List<SObject> rows = Database.query(query);
                if(rows.isEmpty()) continue;
                SObject ura=rows[0].getSObject('UserRecordAccess');
                row.put(kind+mode,new List<Object>{ura.get('HasReadAccess'),ura.get('HasEditAccess'),ura.get('HasDeleteAccess'),ura.get('HasTransferAccess'),ura.get('HasAllAccess'),ura.get('MaxAccessLevel')});
            }
        }
        return row;
    }
}