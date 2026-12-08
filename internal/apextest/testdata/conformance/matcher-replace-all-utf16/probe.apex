List<String> observations = new List<String>();
List<String> patterns = new List<String>{'', '', 'x*', '', 'x*', '', 'x*'};
List<String> inputs = new List<String>{'\uD83D\uDE00', 'a\uD83D\uDE00b', '\uD83D\uDE00', 'aa\uD83D\uDE00b', 'aa\uD83D\uDE00b', '\uD83D\uDE00\uD83D\uDE00', 'x\uD83D\uDE00x\uD83D\uDE00'};
for (Integer i = 0; i < patterns.size(); i++) {
    String replacement = Pattern.compile(patterns[i]).matcher(inputs[i]).replaceAll('-');
    observations.add(String.valueOf(replacement.length()) + ':' + replacement.replace('\uD83D','H').replace('\uDE00','L'));
}
String observation = String.join(observations, '|');
System.debug('GLADE_OBS=' + observation);
