String operand = null;
String result = 'prefix:';
try {
    result += +operand;
    System.debug('UNARY_PLUS|compound|null|ok|' + result);
} catch (Exception e) {
    System.debug('UNARY_PLUS|compound|null|error|' + e.getTypeName());
}
try {
    String value = +operand;
    System.debug('UNARY_PLUS|standalone|null|ok|' + String.valueOf(value == null));
} catch (Exception e) {
    System.debug('UNARY_PLUS|standalone|null|error|' + e.getTypeName());
}
operand = 'text';
result = 'prefix:';
result += +operand;
System.debug('UNARY_PLUS|compound|text|ok|' + result);
