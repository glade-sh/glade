String out;
try {
    final List<String> values = new List<String>{'cobalt'};
    values[-1]++;
    out = 'value=' + values[0];
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
