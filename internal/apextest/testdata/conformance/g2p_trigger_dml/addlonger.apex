String out;
try {
    List<String> v = new List<String>{'one','two','three'};
    v.add(v.size(), 'cobalt');
    out = 'size=' + v.size();
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
