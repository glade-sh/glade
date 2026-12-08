PageReference selected = Page.NprvPiParent;
String prefix = 'INT6|rv-vf-named-include-after-malformed-edit|parent|';
System.debug(LoggingLevel.ERROR, prefix + 'lookup|' + selected.getUrl().toLowerCase().endsWith('/nprvpiparent'));
try {
    String content = selected.getContent().toString();
    System.debug(LoggingLevel.ERROR, prefix + 'render|'
        + content.contains('INTRV_VF_ORIGINAL_CHILD') + '|'
        + content.contains('INTRV_VF_EDITED_CHILD') + '|'
        + content.contains('INTRV_VF_PARENT'));
} catch (Exception failure) {
    System.debug(LoggingLevel.ERROR, prefix + 'render-error|' + failure.getTypeName());
}
