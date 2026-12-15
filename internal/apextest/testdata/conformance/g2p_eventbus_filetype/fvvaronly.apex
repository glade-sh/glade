String out;
try {
    List<FileEvent> r = new List<FileEvent>{new FileEvent()};
    EventBus.publish(r);
    out = 'accepted';
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
