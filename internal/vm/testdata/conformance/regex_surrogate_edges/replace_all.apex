List<String> observations = new List<String>();
String pair = '\uD83D\uDE00';
List<String> inputs = new List<String>{pair + 'a', pair, 'b' + pair + 'a', pair + pair, 'ba', '\uD83Da', '\uDE00a', pair + '\n', ''};
for (Integer i = 0; i < inputs.size(); i++) {
    for (String expression : new List<String>{'(?=.)', '(?=.)|$', '(?=a)', '(?=.)|.', '^|.'}) {
        String result = inputs[i].replaceAll(expression, '!');
        String entry = i + '/' + expression + '=' + JSON.serialize(result.getChars());
        observations.add(entry);
        System.debug('GLADE_OBS=' + entry);
    }
}
