String out;
try {
    FileEvent f = new FileEvent();
    out = 'created';
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
