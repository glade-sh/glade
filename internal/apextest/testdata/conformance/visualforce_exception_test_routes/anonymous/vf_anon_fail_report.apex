String r;
try {
    Blob body = Page.VfFailPage.getContent();
    r = 'no exception';
} catch (Exception e) {
    r = 'type=' + e.getTypeName() + '|message=' + e.getMessage() + '|cause=' + (e.getCause() == null ? 'null' : e.getCause().getTypeName() + ':' + e.getCause().getMessage());
}
System.assert(false, 'P|vf|fail_content|' + r);
