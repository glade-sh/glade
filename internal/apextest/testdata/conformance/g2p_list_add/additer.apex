String out;
try {
    List<String> v = new List<String>{'one','two'};
    for (String e : v) { v.add(v.size(), e); }
    out = 'size=' + v.size();
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
