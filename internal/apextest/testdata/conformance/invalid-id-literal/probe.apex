try {
    Id invalidId = '!!!!!!!!!!!!!!!';
    System.debug('ORACLE_INVALID_ID|value=' + String.valueOf(invalidId));
} catch (Exception e) {
    System.debug('ORACLE_INVALID_ID|exception=' + e.getTypeName() + '|' + e.getMessage());
}
