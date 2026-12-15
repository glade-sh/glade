@IsTest
private class VfContentProbeTest {
    @IsTest
    static void failDirect() {
        Blob body = Page.VfFailPage.getContent();
    }
    @IsTest
    static void failReport() {
        String r;
        try {
            Blob body = Page.VfFailPage.getContent();
            r = 'no exception';
        } catch (Exception e) {
            r = 'type=' + e.getTypeName() + '|message=' + e.getMessage() + '|cause=' + (e.getCause() == null ? 'null' : e.getCause().getTypeName() + ':' + e.getCause().getMessage());
        }
        System.assert(false, 'P|vf|fail_content|' + r);
    }
    @IsTest
    static void okReport() {
        String r;
        try {
            Blob body = Page.VfOkPage.getContent();
            r = 'no exception';
        } catch (Exception e) {
            r = 'type=' + e.getTypeName() + '|message=' + e.getMessage() + '|cause=' + (e.getCause() == null ? 'null' : e.getCause().getTypeName() + ':' + e.getCause().getMessage());
        }
        System.assert(false, 'P|vf|ok_content|' + r);
    }
    @IsTest
    static void failRethrow() {
        try {
            Blob body = Page.VfFailPage.getContent();
        } catch (VisualforceException e) {
            throw e;
        }
    }
    @IsTest
    static void failWrap() {
        try {
            Blob body = Page.VfFailPage.getContent();
        } catch (Exception e) {
            throw new VfWrapException('wrapped', e);
        }
    }
    @IsTest
    static void failWrapReport() {
        String r;
        try {
            try {
                Blob body = Page.VfFailPage.getContent();
            } catch (Exception first) {
                throw new VfWrapException('wrapped', first);
            }
            r = 'no exception';
        } catch (Exception e) {
            r = 'type=' + e.getTypeName() + '|message=' + e.getMessage() + '|cause=' + (e.getCause() == null ? 'null' : e.getCause().getTypeName() + ':' + e.getCause().getMessage());
        }
        System.assert(false, 'P|vf|fail_wrap|' + r);
    }
}
