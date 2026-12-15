String emptyPattern = Pattern.compile('').matcher('a\uD83D\uDE00b').replaceAll('-');
String starPattern = Pattern.compile('x*').matcher('\uD83D\uDE00').replaceAll('-');
String observed = '';
for (String value : new List<String>{emptyPattern, starPattern}) {
    List<String> units = new List<String>();
    for (Integer index = 0; index < value.length(); index++) {
        units.add(String.valueOf(value.charAt(index)));
    }
    observed += '[' + String.join(units, ',') + ']';
}
