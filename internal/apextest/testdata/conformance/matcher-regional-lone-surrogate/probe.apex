String hi = '\uD83D';
List<String> results = new List<String>();
for (Boolean transparent : new List<Boolean>{false, true}) {
    for (String operation : new List<String>{'find', 'lookingAt', 'matches'}) {
        String prefix = transparent ? 'Z' : '';
        Matcher m = Pattern.compile(hi).matcher(prefix + hi + 'X').region(prefix.length(), prefix.length() + 1);
        m.useTransparentBounds(transparent);
        Boolean found;
        if (operation == 'find') {
            found = m.find();
        } else if (operation == 'lookingAt') {
            found = m.lookingAt();
        } else {
            found = m.matches();
        }
        results.add(operation + ':' + found + (found ? ':' + m.start() + '-' + m.end() + ':' + m.group().charAt(0) : ''));
    }
}
String observation = String.join(results, '|');
System.debug('GLADE_OBS=' + observation);
