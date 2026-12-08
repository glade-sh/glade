String out;
try {
    final List<Long> values = new List<Long>{2L};
    --values[-1];
    out = 'value=' + values[0];
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
