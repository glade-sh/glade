Matcher m = Pattern.compile('^|.').matcher('😀');
List<Integer> units = m.replaceAll('-').getChars();
Boolean hitEnd = m.hitEnd();
Boolean requireEnd = m.requireEnd();
m.usePattern(Pattern.compile('.'));
Boolean found = m.find();
String observation = JSON.serialize(units) + '|' + hitEnd + '|' + requireEnd + '|' + found;
System.debug('GLADE_OBS=' + observation);
