String out;
try {
    final List<Integer> v = new List<Integer>{2};
    v[-0]++;
    out = 'value=' + v[0];
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
