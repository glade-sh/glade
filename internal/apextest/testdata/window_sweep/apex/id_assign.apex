String obs = '';
try {
  Id fifteen = 'abc0000000000xyz';
  obs += 'fifteen=' + String.valueOf(fifteen);
} catch (Exception e) {
  obs += 'fifteen=' + e.getTypeName() + ':' + e.getMessage();
}
try {
  Id eighteen = 'abc0000000000xyzZZZ';
  obs += '|eighteen=' + String.valueOf(eighteen);
} catch (Exception e) {
  obs += '|eighteen=' + e.getTypeName() + ':' + e.getMessage();
}
observed = 'ID_SWP|' + obs;
