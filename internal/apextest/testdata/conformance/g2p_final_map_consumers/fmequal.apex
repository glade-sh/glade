Long control = 25L;
Boolean controlResult = control == 25L;
String out;
try {
    final Map<String,Sup> m = new Map<String,Sup>{'k' => new Sup()};
    Long s = ++m.get('k').count;
    Boolean observed = s == 25L;
    out = 'value=' + observed;
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=control=' + controlResult + ';' + out);
