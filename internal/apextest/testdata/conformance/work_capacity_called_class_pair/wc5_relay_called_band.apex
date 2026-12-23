// The anonymous block runs at the case API; Wc5RelayAt55 and Wc5RelayAt57
// must stay deployed at 55.0 and 57.0 (fixed meta apiVersion).
String a; String b;
try { a = Wc5RelayAt55.run(); } catch (Exception e) { a = 'EXC ' + e.getTypeName(); }
try { b = Wc5RelayAt57.run(); } catch (Exception e) { b = 'EXC ' + e.getTypeName(); }
System.debug('OBS at55=' + a + ' at57=' + b);
