String out;
try {
    Id specimen = '001ABCdef2345é';
    out = 'accepted';
} catch (Exception problem) {
    out = problem.getTypeName();
}
System.assert(false, 'R3G1=' + out);
