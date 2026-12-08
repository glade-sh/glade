String lone = String.format('it\'s {0}', new List<Object>{'X'});
String quoted = String.format('a \'{0}\' tail', new List<Object>{'Y'});
String ctl = String.format('plain {0}', new List<Object>{'Z'});
observed = 'FMT_OBS|lone=[' + lone + ']|quoted=[' + quoted + ']|ctl=[' + ctl + ']';
