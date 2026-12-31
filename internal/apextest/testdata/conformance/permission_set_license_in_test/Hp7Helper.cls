public with sharing class Hp7Helper {
    public static String look() { Integer r = 0, n = 0; for (PermissionSet p : [SELECT Id, License.Name FROM PermissionSet]) { r++; if (p.License != null) n++; } return r + '|' + n; }
}
