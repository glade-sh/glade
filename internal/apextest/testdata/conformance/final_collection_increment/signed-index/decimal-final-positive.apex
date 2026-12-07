String out;
try {
    final List<Decimal> values = new List<Decimal>{2.0};
    values[+0]--;
    out = 'value=' + values[0];
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
