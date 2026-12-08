String out;
try {
    List<Integer> values = new List<Integer>{1,2};
    values.add(values.size(), 3);
    out = 'size=' + values.size();
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
