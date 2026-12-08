try {
    Id value = '!!!!!!!!!!!!!!!';
    System.debug('CONTROL|value=' + String.valueOf(value));
} catch (Exception e) {
    System.debug('CONTROL|exception=' + e.getTypeName() + '|' + e.getMessage());
}
