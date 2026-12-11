String out;
try {
    List<FileEvent> r = new List<FileEvent>();
    out = 'declared';
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
