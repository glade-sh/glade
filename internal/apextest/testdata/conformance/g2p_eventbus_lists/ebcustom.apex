String out;
try {
    EventBus.publish(new List<G2PObj__c>{new G2PObj__c()});
    out = 'accepted';
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
