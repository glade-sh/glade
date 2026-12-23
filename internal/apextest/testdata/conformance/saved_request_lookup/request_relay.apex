String outcome;
try {
    VersionBridge.forward();
    outcome = 'assigned';
} catch (SObjectException error) {
    outcome = error.getTypeName();
}
