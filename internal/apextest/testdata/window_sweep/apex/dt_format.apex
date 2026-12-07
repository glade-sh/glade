Datetime d = Datetime.newInstance(2022, 6, 15, 12, 0, 0);
String springObs;
try {
  Datetime spring = Datetime.parse('2022-03-13 02:30:00');
  springObs = spring == null ? 'null' : spring.format('yyyy-MM-dd HH:mm:ss');
} catch (Exception e) {
  springObs = e.getTypeName() + ':' + e.getMessage();
}
observed = 'DT_SWP|fmt=[' + d.format() + ']|fmtS=[' + d.format('yyyy-MM-dd HH:mm:ss') + ']|fmtGmt=[' + d.formatGmt('yyyy-MM-dd HH:mm:ss') + ']|parseDst=[' + springObs + ']';
