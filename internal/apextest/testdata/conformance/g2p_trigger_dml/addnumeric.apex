String out;
try {
    List<Integer> v = new List<Integer>{1,2};
    v.add(v.size(), 3);
    out = 'size=' + v.size();
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
