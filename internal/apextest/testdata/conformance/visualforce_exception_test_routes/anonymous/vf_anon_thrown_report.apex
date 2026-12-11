String r;
try {
    if (r == null) {
        throw new VisualforceException('x');
    }
    r = 'no exception';
} catch (Exception e) {
    r = 'type=' + e.getTypeName() + '|message=' + e.getMessage() + '|cause=' + (e.getCause() == null ? 'null' : e.getCause().getTypeName() + ':' + e.getCause().getMessage());
}
System.assert(false, 'P|vf|thrown|' + r);
