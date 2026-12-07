String framed = Pattern.compile('').matcher('Q\uD834\uDD1EZ').replaceAll('~+');
String star = Pattern.compile('z*').matcher('z\uD83D\uDE80z').replaceAll('LR');
String unframed = Pattern.compile('q*').matcher('\uD83D\uDE80').replaceAll('#');
String observed = '';
for (String value : new List<String>{framed, star, unframed}) {
    List<String> units = new List<String>();
    for (Integer index = 0; index < value.length(); index++) {
        units.add(String.valueOf(value.charAt(index)));
    }
    observed += '[' + String.join(units, ',') + ']';
}
