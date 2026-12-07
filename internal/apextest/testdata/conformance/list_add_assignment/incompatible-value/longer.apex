String out;
try {
    List<String> values = new List<String>{'one','two','three'};
    values.add(values.size(), 'cobalt');
    out = 'size=' + values.size();
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
