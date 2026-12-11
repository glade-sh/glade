String out;
try {
    Integer i = -1;
    final List<Integer> v = new List<Integer>{2};
    v[i]++;
    out = 'value=' + v[0];
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
