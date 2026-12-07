String out;
try {
    List<String> values = new List<String>{'one','two'};
    for (String element : values) { values.add(values.size(), element); }
    out = 'size=' + values.size();
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
