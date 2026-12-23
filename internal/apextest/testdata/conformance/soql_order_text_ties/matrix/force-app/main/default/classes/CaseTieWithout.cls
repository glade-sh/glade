public without sharing class CaseTieWithout {
    public static String go(Set<Id> ids) {
        return CaseTieKit.run('SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name', ids) + ' desc=' + CaseTieKit.run('SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name DESC', ids);
    }
}
