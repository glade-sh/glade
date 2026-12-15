String out;
try {
    final Map<String,List<Integer>> m = new Map<String,List<Integer>>{'a' => new List<Integer>{2}};
    m.get('a')[-1]++;
    out = 'value=' + m.get('a')[0];
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
