G5GlobalHash.calls = 0;
G5NullHash.calls = 0;
Integer globalHash = System.hashCode(new G5GlobalHash());
String observed = 'global=' + (globalHash == 613 ? '613' : 'identity') + ';calls=' + G5GlobalHash.calls;
try {
    Integer nullHash = System.hashCode(new G5NullHash());
    observed += ';null=' + (nullHash == null || nullHash == 0 ? String.valueOf(nullHash) : 'identity');
} catch (Exception error) {
    observed += ';null=' + error.getTypeName();
}
observed += ';calls=' + G5NullHash.calls;
