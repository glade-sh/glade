@IsTest private class JnT {
    private static String s = '';
    private static User u;
    private static Id ps;
    private static Boolean userToo = false;
    @TestSetup static void setup() { JnKit.setup(); }
    private static void begin() {
        u = JnKit.u(); ps = [SELECT Id FROM PermissionSet WHERE Name = 'JsSes'].Id;
        System.runAs(new User(Id = UserInfo.getUserId())) { insert new List<PermissionSetAssignment>{ new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = ps), new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = ps) }; }
    }
    private static void look(String k) { s += '\n' + k + '=' + Schema.sObjectType.JsN__c.isAccessible() + ',' + FeatureManagement.checkPermission('JsCP'); try { s += ',' + Database.query('SELECT Id FROM JsN__c WITH USER_MODE').size(); } catch (Exception e) { s += ',' + JnKit.err(e).left(30); } }
    private static void sessions(String k) { try { s += '\n' + k + '=' + [SELECT COUNT() FROM AuthSession WHERE UsersId = :UserInfo.getUserId()] + ',' + [SELECT COUNT() FROM AuthSession] + ',' + (UserInfo.getSessionId() == null); } catch (Exception e) { s += '\n' + k + '=' + JnKit.err(e); } }
    private static SessionPermSetActivation row(Id user, Id session) { SessionPermSetActivation a = new SessionPermSetActivation(PermissionSetId = ps); if (user != null && userToo) a.put('UserId', user); if (session != null) a.put('AuthSessionId', session); return a; }
    private static Id session(Id user) { List<AuthSession> x = [SELECT Id FROM AuthSession WHERE UsersId = :user LIMIT 1]; return x.isEmpty() ? null : x[0].Id; }
    private static void put(String k, SObject r) { try { s += '\n' + k + '=' + JnKit.sr(Database.insert(r, false)); } catch (Exception e) { s += '\n' + k + '=' + JnKit.err(e); } }
    private static void done() { throw new JnKit.JsException('JSROWS' + s); }
    private static Id fake() { return Id.valueOf('0Ak' + ps.to15().substring(3)); }
    @IsTest static void none() { begin(); look('self'); sessions('selfs'); System.runAs(u) { look('user'); sessions('users'); } done(); }
    @IsTest static void userNoSession() { begin(); System.runAs(u) { put('ins', row(u.Id, null)); look('in'); } System.runAs(u) { look('next'); } s += '\nrows=' + [SELECT COUNT() FROM SessionPermSetActivation]; done(); }
    @IsTest static void adminNoSession() { begin(); put('ins', row(u.Id, null)); System.runAs(u) { look('next'); } s += '\nrows=' + [SELECT COUNT() FROM SessionPermSetActivation]; done(); }
    @IsTest static void adminOwnSession() { begin(); put('ins', row(u.Id, session(UserInfo.getUserId()))); System.runAs(u) { look('next'); } s += '\nrows=' + [SELECT COUNT() FROM SessionPermSetActivation]; done(); }
    @IsTest static void adminFakeSession() { begin(); put('ins', row(u.Id, fake())); System.runAs(u) { look('next'); } s += '\nrows=' + [SELECT COUNT() FROM SessionPermSetActivation]; done(); }
    @IsTest static void userFakeSession() { begin(); System.runAs(u) { put('ins', row(u.Id, fake())); look('in'); } System.runAs(u) { look('next'); } done(); }
    @IsTest static void selfOwn() { begin(); put('ins', row(UserInfo.getUserId(), session(UserInfo.getUserId()))); look('now'); System.runAs(new User(Id = UserInfo.getUserId())) { look('block'); } s += '\nrows=' + [SELECT COUNT() FROM SessionPermSetActivation]; done(); }
    @IsTest static void selfNone() { begin(); put('ins', row(UserInfo.getUserId(), null)); look('now'); System.runAs(new User(Id = UserInfo.getUserId())) { look('block'); } done(); }
    @IsTest static void adminBlock() { begin(); System.runAs(new User(Id = UserInfo.getUserId())) { put('ins', row(u.Id, session(UserInfo.getUserId()))); put('ins2', row(u.Id, null)); } System.runAs(u) { look('next'); } done(); }
    @IsTest static void putUser() { begin(); userToo = true; try { row(u.Id, null); s += '\nput=ok'; } catch (Exception e) { s += '\nput=' + JnKit.err(e); } done(); }
    @IsTest static void statement() { begin(); try { insert row(u.Id, session(UserInfo.getUserId())); s += '\nins=ok'; } catch (Exception e) { s += '\nins=' + JnKit.err(e); } System.runAs(u) { look('next'); } done(); }
}
