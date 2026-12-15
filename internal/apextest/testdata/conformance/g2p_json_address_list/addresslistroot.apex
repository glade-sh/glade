String out;
try {
    Object parsed = JSON.deserialize('[[1]]', List<System.Address>.class);
    out = 'accepted=' + (parsed != null);
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
