String out;
try {
    Object parsed = JSON.deserialize('{"items":[{"city":"A"},[1]]}', Crate.class);
    out = 'accepted=' + (parsed != null);
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
