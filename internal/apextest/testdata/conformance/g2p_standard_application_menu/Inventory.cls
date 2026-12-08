@IsTest private class G2AppInventoryAPINUM {
    private class InventoryException extends Exception {}
    private static String observeMenu() {
        List<String> rows = new List<String>();
        for (AppMenuItem item : [SELECT Name, Type, Label FROM AppMenuItem WITH SYSTEM_MODE]) {
            rows.add(String.valueOf(item.Name)+'~'+String.valueOf(item.Type)+'~'+String.valueOf(item.Label));
        }
        rows.sort();
        return String.join(rows,'|');
    }
    @IsTest static void inventory() {
        User plain = G2MenuSupport.subject('Standard User');
        User assigned = G2MenuSupport.subject('Standard User');
        G2MenuSupport.grant(assigned);
        List<String> result = new List<String>();
        System.runAs(plain) { result.add(observeMenu()); }
        System.runAs(assigned) { result.add(observeMenu()); }
        throw new InventoryException('STOCK{'+String.join(result,';;')+'}');
    }
}
