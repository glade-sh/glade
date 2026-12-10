String out;
try {
    final Map<String,Sup> m = new Map<String,Sup>{'k' => new Sup()};
    Long s = ++m.get('k').count;
    out = 'value=' + s.format();
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
