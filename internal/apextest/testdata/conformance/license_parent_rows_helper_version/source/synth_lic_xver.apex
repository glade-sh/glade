String out = '';
for (String h : new List<String>{'Ho', 'Hw'}) {
    for (String v : new List<String>{'62', '68'}) {
        String n = 'SynthLic' + h + '_' + v;
        Callable c = (Callable) Type.forName(n).newInstance();
        out += ' ' + h + v + '=' + c.call('counts', null);
    }
}
System.debug('OBS' + out);
