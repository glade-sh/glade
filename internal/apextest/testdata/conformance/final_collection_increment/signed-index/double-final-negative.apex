String out;
try {
    final List<Double> values = new List<Double>{2.0};
    --values[-1];
    out = 'value=' + values[0];
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
