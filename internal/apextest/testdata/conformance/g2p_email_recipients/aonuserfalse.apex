String out;
try {
    Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
    m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic');
    m.setTargetObjectId(UserInfo.getUserId()); m.setSaveAsActivity(false);
    try { Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{m}, true); out = 'sent'; } catch (System.EmailException ee) { out = ee.getTypeName() + ': ' + ee.getMessage() + '|n=' + ee.getNumDml(); for (Integer i = 0; i < ee.getNumDml(); i++) { out += '|' + ee.getDmlType(i) + ':' + ee.getDmlMessage(i) + ':' + ee.getDmlFieldNames(i) + ':' + (ee.getDmlId(i) == null) + ':' + ee.getDmlIndex(i); } }
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
