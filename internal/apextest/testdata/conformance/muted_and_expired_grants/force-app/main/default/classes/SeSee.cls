public with sharing class SeSee {
    public static String look(List<Id> ids, AccessLevel a) { try { return String.valueOf(Database.query('SELECT Id FROM SePriv__c WHERE Id IN :ids', a).size()); } catch (Exception e) { return '!' + e.getMessage(); } }
    public static String plain(List<Id> ids) { try { return String.valueOf([SELECT Id FROM SePriv__c WHERE Id IN :ids].size()); } catch (Exception e) { return '!' + e.getMessage(); } }
    public static String change(Id i, AccessLevel a) { try { Database.SaveResult r = Database.update(new SePriv__c(Id = i, Note__c = 'changed'), false, a); return r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode().name() + ' {' + r.getErrors()[0].getMessage() + '}'; } catch (Exception e) { return '!' + e.getTypeName() + ' ' + e.getMessage(); } }
}
