@IsTest private class IdRouteControl1Test { @IsTest static void probe() {
try {
    Id value = '!!!!!!!!!!!!!!!';
    System.debug('CONTROL|value=' + String.valueOf(value));
} catch (Exception e) {
    System.debug('CONTROL|exception=' + e.getTypeName() + '|' + e.getMessage());
}
} }
