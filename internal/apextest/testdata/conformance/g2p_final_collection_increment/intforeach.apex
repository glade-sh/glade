String out;
try {
    for (List<Integer> v : new List<List<Integer>>{new List<Integer>{2}}) { v[-1]++; }
    out = 'done';
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
