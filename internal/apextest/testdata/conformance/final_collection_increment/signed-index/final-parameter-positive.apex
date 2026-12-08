String out;
try {
    out = new Trial().step(new List<Integer>{2});
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
