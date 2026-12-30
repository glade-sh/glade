public with sharing class SgLook {
    static String no(Exception e) { return '!' + e.getTypeName() + ' ' + e.getMessage().left(80); }
    public static String plain(List<Id> i) { try { return String.valueOf([SELECT Id FROM SePriv__c WHERE Id IN :i].size()); } catch (Exception e) { return no(e); } }
    public static String enforced(List<Id> i) { try { return String.valueOf([SELECT Id FROM SePriv__c WHERE Id IN :i WITH SECURITY_ENFORCED].size()); } catch (Exception e) { return no(e); } }
    public static String change(Id i) { try { Database.SaveResult r = Database.update(new SePriv__c(Id = i, Name = 'changed'), false); return r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode().name() + ' {' + r.getErrors()[0].getMessage() + '}'; } catch (Exception e) { return no(e); } }
}
