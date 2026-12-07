String hi = '\uD83D';
String bare = hi + '\\b{g}';
Pattern p = Pattern.compile(bare);
String capture = '(' + hi + ')\\b{g}';
Matcher captured = Pattern.compile(capture).matcher(hi);
Boolean captureFound = captured.find();
List<String> observations = new List<String>{
    'P1=' + Pattern.matches(bare, hi) + ',' + p.matcher(hi).find() + ',' +
        p.matcher(hi).lookingAt() + ',' + p.matcher(hi).matches() + ',' +
        captureFound + (captureFound ? ':' + captured.start(1) + '-' + captured.end(1) + ':' + captured.group(1).charAt(0) : '')
};
String observation = String.join(observations, '|');
System.debug('GLADE_OBS=' + observation);
