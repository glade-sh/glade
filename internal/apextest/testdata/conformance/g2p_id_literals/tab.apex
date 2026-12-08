String out;
try {
    Id specimen = '001ABCdef23456\t';
    out = 'accepted';
} catch (Exception problem) {
    out = problem.getTypeName();
}
System.assert(false, 'R3G1=' + out);
