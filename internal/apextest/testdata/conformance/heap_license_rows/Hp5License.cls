@IsTest private class Hp5License {
    static void out(Integer before, Integer after, Integer rows) { System.assert(false, 'H|' + before + '|' + after + '|' + rows); }
    @IsTest static void empty() { Integer b = Limits.getHeapSize(); Integer a = Limits.getHeapSize(); out(b, a, 0); }
    @IsTest static void inventory() {
        Map<String, Integer> n = new Map<String, Integer>();
        for (PermissionSet p : [SELECT License.Name, IsOwnedByProfile FROM PermissionSet]) {
            String k = (p.License == null ? 'none' : p.License.Name) + (p.IsOwnedByProfile ? '/profile' : '/set');
            n.put(k, (n.containsKey(k) ? n.get(k) : 0) + 1);
        }
        List<String> keys = new List<String>(n.keySet()); keys.sort(); String s = '';
        for (String k : keys) s += k + '=' + n.get(k) + ';';
        System.assert(false, 'H|' + s);
    }
    @IsTest static void allRows() { Integer b = Limits.getHeapSize(); List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet]; Integer a = Limits.getHeapSize(); out(b, a, p.size()); }
    @IsTest static void idOnly() { Integer b = Limits.getHeapSize(); List<PermissionSet> p = [SELECT Id FROM PermissionSet]; Integer a = Limits.getHeapSize(); out(b, a, p.size()); }
    @IsTest static void withoutLicense() { Integer b = Limits.getHeapSize(); List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet WHERE LicenseId = null]; Integer a = Limits.getHeapSize(); out(b, a, p.size()); }
    @IsTest static void without1() { Integer b = Limits.getHeapSize(); List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet WHERE LicenseId = null LIMIT 1]; Integer a = Limits.getHeapSize(); out(b, a, p.size()); }
    @IsTest static void without2() { Integer b = Limits.getHeapSize(); List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet WHERE LicenseId = null LIMIT 2]; Integer a = Limits.getHeapSize(); out(b, a, p.size()); }
    @IsTest static void withLicense() { Integer b = Limits.getHeapSize(); List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet WHERE LicenseId != null]; Integer a = Limits.getHeapSize(); out(b, a, p.size()); }
    @IsTest static void same1() { Integer b = Limits.getHeapSize(); List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet WHERE License.Name = 'Salesforce' LIMIT 1]; Integer a = Limits.getHeapSize(); out(b, a, p.size()); }
    @IsTest static void same2() { Integer b = Limits.getHeapSize(); List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet WHERE License.Name = 'Salesforce' LIMIT 2]; Integer a = Limits.getHeapSize(); out(b, a, p.size()); }
    @IsTest static void same3() { Integer b = Limits.getHeapSize(); List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet WHERE License.Name = 'Salesforce' LIMIT 3]; Integer a = Limits.getHeapSize(); out(b, a, p.size()); }
    @IsTest static void longer1() { Integer b = Limits.getHeapSize(); List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet WHERE License.Name = 'Salesforce Platform' LIMIT 1]; Integer a = Limits.getHeapSize(); out(b, a, p.size()); }
}
