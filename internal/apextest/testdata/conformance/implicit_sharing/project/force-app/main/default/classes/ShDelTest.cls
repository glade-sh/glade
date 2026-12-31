@IsTest private class ShDelTest {
    static String one(Boolean ok, List<Database.Error> errors) {
        if (ok) return 'success';
        return errors[0].getStatusCode() + ' ' + errors[0].getMessage().trim() + ' (' + String.join(errors[0].getFields(), ',') + ')';
    }
    static void ask(String kind, String who) {
        User me = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId()]; System.runAs(me) { ShMore.makeUsers(ShMore.WHO); } ShMore.load();
        String block = kind == 'Account' ? 'Own' : kind.left(3); ShMore.seed(block); if (kind == 'Account') ShMore.seed('Shr');
        String name = kind == 'Account' ? (who == 'noRole' ? 'Shr.u-E-EEE' : 'Own.i-none') : block + (who == 'noRole' ? '.uE' : '.ownN');
        SObject r = Database.query('SELECT Id FROM ' + kind + ' WHERE ' + (kind == 'Account' ? '' : 'Account.') + 'Name = :name' + (kind == 'Contact' ? ' AND LastName = \'c\'' : kind == 'Case' ? ' AND Subject = \'c\'' : kind == 'Opportunity' ? ' AND Name = \'c\'' : ''), AccessLevel.SYSTEM_MODE)[0];
        User reader = ShMore.us.get(who == 'owner' ? 'none' : who); Id uid = reader.Id; Id rid = r.Id; String s;
        UserRecordAccess a = [SELECT RecordId, HasReadAccess, HasEditAccess, HasDeleteAccess, HasTransferAccess, HasAllAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :uid AND RecordId = :rid WITH SYSTEM_MODE];
        s = 'max ' + a.MaxAccessLevel + ' read ' + a.HasReadAccess + ' edit ' + a.HasEditAccess + ' delete ' + a.HasDeleteAccess + ' transfer ' + a.HasTransferAccess + ' all ' + a.HasAllAccess;
        Savepoint sp = Database.setSavepoint();
        System.runAs(reader) {
            s += ' | object deletable ' + rid.getSobjectType().getDescribe().isDeletable();
            for (String o : new List<String>{ 'other', 'read' }) {
                SObject y = rid.getSobjectType().newSObject(rid); y.put('OwnerId', ShMore.us.get(o).Id); Database.SaveResult v = Database.update(y, false, AccessLevel.USER_MODE);
                s += ' | new owner ' + (o == 'other' ? 'admin' : o) + ': ' + one(v.isSuccess(), v.getErrors()); Database.rollback(sp); sp = Database.setSavepoint();
            }
            Database.DeleteResult d = Database.delete(rid.getSobjectType().newSObject(rid), false, AccessLevel.USER_MODE); s += ' | delete: ' + one(d.isSuccess(), d.getErrors());
        }
        throw new ShMore.ShException('SHROWS' + s);
    }
    @IsTest static void Acc_owner_plain() { ask('Account', 'owner'); }
    @IsTest static void Acc_boss_plain() { ask('Account', 'boss'); }
    @IsTest static void Con_owner_plain() { ask('Contact', 'owner'); }
    @IsTest static void Con_boss_plain() { ask('Contact', 'boss'); }
    @IsTest static void Cas_owner_plain() { ask('Case', 'owner'); }
    @IsTest static void Cas_boss_plain() { ask('Case', 'boss'); }
    @IsTest static void Opp_owner_plain() { ask('Opportunity', 'owner'); }
    @IsTest static void Opp_boss_plain() { ask('Opportunity', 'boss'); }
}
