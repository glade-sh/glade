public class UserFieldProbe {
    static String err(Exception e) { return e.getTypeName() + ':' + e.getMessage().left(90); }
    public static Map<String,Object> observe() {
        Map<String,Object> o = new Map<String,Object>();
        Map<String,Schema.SObjectField> m = Schema.SObjectType.User.fields.getMap();
        for (String f : new List<String>{'userpermissionsjigsawprospectinguser', 'userpermissionsknowledgeuser'}) {
            Schema.SObjectField t = m.get(f);
            o.put('desc_' + f, t == null ? 'absent' : 'present:acc=' + t.getDescribe().isAccessible());
        }
        o.put('describeSize', m.size());
        for (String f : new List<String>{'UserPermissionsJigsawProspectingUser', 'UserPermissionsKnowledgeUser', 'UserPermissionsNoSuchThing'}) {
            try { Database.query('SELECT ' + f + ' FROM User LIMIT 1'); o.put('dyn_' + f, 'ok'); } catch (Exception e) { o.put('dyn_' + f, err(e)); }
            try { Database.query('SELECT CreatedBy.' + f + ' FROM Opportunity LIMIT 1'); o.put('rel_' + f, 'ok'); } catch (Exception e) { o.put('rel_' + f, err(e)); }
        }
        return o;
    }
}
