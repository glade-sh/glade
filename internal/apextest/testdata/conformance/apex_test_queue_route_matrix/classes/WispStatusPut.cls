public without sharing class WispStatusPut {
    public static String run(SObject entry, Object value) {
        try {
            entry.put('Status', value);
            return 'PUT=' + String.valueOf(entry.get('Status'));
        } catch (SObjectException error) {
            return 'EXC ' + error.getMessage();
        }
    }
}
