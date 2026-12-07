List<String> observations = new List<String>();
List<String> inputs = new List<String>{'', 'x', 'xy', '\uD83D\uDE00', 'x\ny', 'x\n', '\uD83D\uDE00x'};
List<String> expressions = new List<String>{'(?=.)', '(?=.)|$', '(?=.)|.', '(?=.)|x', '(?!.)', '^|(?=.)', '$', '^|.'};
for (String method : new List<String>{'replaceAll', 'replaceFirst'}) {
    for (Integer i = 0; i < inputs.size(); i++) {
        for (String expression : expressions) {
            for (String replacement : new List<String>{'!', '$1'}) {
                if (replacement == '$1' && (expression != '(?=.)' || i > 1)) continue;
                String entry = method + '/' + i + '/' + expression + '/' + replacement + '=';
                try {
                    Matcher m = Pattern.compile(expression).matcher(inputs[i]);
                    String result = method == 'replaceAll' ? m.replaceAll(replacement) : m.replaceFirst(replacement);
                    entry += 'units:' + JSON.serialize(result.getChars());
                } catch (Exception ex) {
                    entry += 'exception:' + ex.getTypeName();
                }
                observations.add(entry);
                System.debug('GLADE_OBS=' + entry);
            }
        }
    }
}
