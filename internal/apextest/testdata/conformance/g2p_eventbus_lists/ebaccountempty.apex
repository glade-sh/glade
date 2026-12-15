String out;
try {
    EventBus.publish(new List<Account>());
    out = 'accepted';
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
