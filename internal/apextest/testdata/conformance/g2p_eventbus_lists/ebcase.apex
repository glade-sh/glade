String out;
try {
    List<Case> l = new List<Case>{new Case(Subject='Synthetic')};
    EventBus.publish(l);
    out = 'accepted';
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
