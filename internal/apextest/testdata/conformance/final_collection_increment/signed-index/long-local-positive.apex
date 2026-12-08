String out;
try {
    List<Long> values = new List<Long>{2L};
    ++values[+0];
    out = 'value=' + values[0];
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
