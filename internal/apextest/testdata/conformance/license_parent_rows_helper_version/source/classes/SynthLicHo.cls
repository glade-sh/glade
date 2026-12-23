public without sharing class SynthLicHo implements Callable {
    public Object call(String action, Map<String, Object> args) {
        Integer total = 0;
        Integer lic = 0;
        for (ObjectPermissions r : [SELECT ParentId FROM ObjectPermissions WHERE SobjectType IN ('Account', 'Contact')]) {
            total++;
            String p = String.valueOf(r.ParentId);
            if (p.startsWith('0PL') || p.startsWith('100')) {
                lic++;
            }
        }
        Integer dyn = Database.countQuery('SELECT COUNT() FROM ObjectPermissions WHERE SobjectType IN (\'Account\', \'Contact\')');
        return total + '/' + lic + '/' + dyn;
    }
}
