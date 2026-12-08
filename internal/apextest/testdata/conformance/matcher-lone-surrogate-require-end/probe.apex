String hi = '\uD83D';
Matcher m = Pattern.compile(hi + '$(?=b)').matcher(hi);
Boolean found = m.find();
String observation = found + '|' + m.hitEnd() + '|' + m.requireEnd();
System.debug('GLADE_OBS=' + observation);
