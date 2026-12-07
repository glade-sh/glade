String out;
try {
    Object parsed = JSON.deserialize('\r\n\t[1]', System.Address.class);
    out = 'accepted=' + (parsed != null);
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
