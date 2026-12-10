String out;
try {
    final List<Double> v = new List<Double>{2.0};
    v[-1]++;
    out = 'value=' + v[0];
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
