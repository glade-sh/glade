String pair = '😀';
String hi = pair.substring(0, 1);
String lo = pair.substring(1, 2);
String joined = String.join(new List<String>{hi, lo}, '');
String observation = String.valueOf(joined.equals(joined.replace('q', '-'))) + '|' +
    (hi + 'q' + lo).replace('q', '').equals(pair);
System.debug('GLADE_OBS=' + observation);
