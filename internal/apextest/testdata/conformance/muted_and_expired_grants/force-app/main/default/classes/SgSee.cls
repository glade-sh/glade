public with sharing class SgSee {
    static String no(Exception e) { return '!' + e.getTypeName() + ' ' + e.getMessage().left(90); }
    public static String look(Id i) { try { return String.valueOf(Database.query('SELECT Id FROM SePriv__c WHERE Id = :i', AccessLevel.SYSTEM_MODE).size()); } catch (Exception e) { return no(e); } }
    public static String user(Id i) { try { return String.valueOf(Database.query('SELECT Id FROM SePriv__c WHERE Id = :i', AccessLevel.USER_MODE).size()); } catch (Exception e) { return no(e); } }
    public static String change(Id i, Boolean u) { try { Database.SaveResult r = Database.update(new SePriv__c(Id = i, Name = 'changed'), false, u ? AccessLevel.USER_MODE : AccessLevel.SYSTEM_MODE); return r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode().name(); } catch (Exception e) { return no(e); } }
}
