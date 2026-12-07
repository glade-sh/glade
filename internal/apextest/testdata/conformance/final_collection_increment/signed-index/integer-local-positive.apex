String out;
try {
    List<Integer> values = new List<Integer>{2};
    values[+0]++;
    out = 'value=' + values[0];
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
