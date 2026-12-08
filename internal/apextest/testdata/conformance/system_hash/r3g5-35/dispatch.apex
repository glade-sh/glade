G5ReedHash.calls = 0;
G5ThornHash.calls = 0;
Integer direct = System.hashCode(new G5ReedHash());
String observed = 'direct=' + (direct == 431 ? '431' : 'identity') + ';calls=' + G5ReedHash.calls;
try {
    System.hashCode(new G5ThornHash());
    observed += ';throw=none';
} catch (Exception error) {
    observed += ';throw=' + error.getMessage();
}
observed += ';calls=' + G5ThornHash.calls;
G5ReedHash.calls = 0;
Map<List<G5ReedHash>, String> keys = new Map<List<G5ReedHash>, String>();
keys.put(new List<G5ReedHash>{new G5ReedHash()}, 'reed');
String lookup = keys.get(new List<G5ReedHash>{new G5ReedHash()});
observed += ';map=' + lookup + ';hashCalled=' + (G5ReedHash.calls > 0);
G5ThornHash.calls = 0;
try {
    Map<List<G5ThornHash>, String> thornKeys = new Map<List<G5ThornHash>, String>();
    thornKeys.put(new List<G5ThornHash>{new G5ThornHash()}, 'thorn');
    observed += ';mapThrow=none';
} catch (Exception error) {
    observed += ';mapThrow=' + error.getMessage();
}
observed += ';mapThrowCalled=' + (G5ThornHash.calls > 0);
