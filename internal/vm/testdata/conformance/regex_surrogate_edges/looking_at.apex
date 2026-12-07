List<String> observations = new List<String>();
for (Integer unit : new List<Integer>{55357, 56832}) {
    String edge = String.fromCharArray(new List<Integer>{unit});
    for (String prefix : new List<String>{'', 'q'}) {
        String input = prefix + edge + 'X';
        Integer startIndex = prefix.length();
        for (Integer width : new List<Integer>{1, 2}) {
            for (Boolean transparent : new List<Boolean>{false, true}) {
                for (Boolean anchoring : new List<Boolean>{false, true}) {
                    List<String> patterns = new List<String>{'\\p{Cs}X', '.*X', '\\p{Cs}X|\\p{Cs}', '\\p{Cs}(?=X)', '.', 'Y'};
                    for (String expression : patterns) {
                        Matcher m = Pattern.compile(expression).matcher(input).region(startIndex, startIndex + width);
                        m.useTransparentBounds(transparent).useAnchoringBounds(anchoring);
                        Boolean found = m.lookingAt();
                        String value = found + ',' + m.hitEnd() + ',' + m.requireEnd();
                        if (found) {
                            value += ',' + m.start() + ',' + m.end() + ',' + JSON.serialize(m.group().getChars());
                        }
                        String key = unit + '/' + startIndex + '/' + width + '/' + transparent + '/' + anchoring + '/' + expression;
                        observations.add(key + '=' + value);
                        System.debug('GLADE_OBS=' + key + '=' + value);
                    }
                }
            }
        }
    }
}
