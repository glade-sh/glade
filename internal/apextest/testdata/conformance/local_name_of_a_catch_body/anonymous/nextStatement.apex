String trail = '';
try {
    Hid.fail('a');
} catch (Exception e) {
    String word = 'local';
    trail += word + ' ';
}
String word = 'second';
try {
    Hid.fail('a');
} catch (Exception e) {
    Integer count = 5;
} finally {
    trail += word + ' ';
}
Integer count = 7;
System.assert(false, 'ROWS\nresult: ' + trail + count);
