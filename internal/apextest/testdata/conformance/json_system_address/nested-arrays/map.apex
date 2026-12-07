String out;
try {
    Object parsed = JSON.deserialize('{"cobalt":[1]}', Map<String,System.Address>.class);
    out = 'accepted=' + (parsed != null);
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
