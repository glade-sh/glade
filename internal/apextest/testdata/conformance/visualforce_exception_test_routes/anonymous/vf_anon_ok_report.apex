String r;
try {
    Blob body = Page.VfOkPage.getContent();
    r = 'no exception';
} catch (Exception e) {
    r = 'type=' + e.getTypeName() + '|message=' + e.getMessage() + '|cause=' + (e.getCause() == null ? 'null' : e.getCause().getTypeName() + ':' + e.getCause().getMessage());
}
System.assert(false, 'P|vf|ok_content|' + r);
