@IsTest
private class WccPrintTest {
    private static Id one = '001000000000001AAA';
    private static Id two = '001000000000002AAA';
    private static Map<Id, SObject> wide() {
        Map<Id, Account> a = new Map<Id, Account>{ one => new Account(Name = 'a') };
        Object o = a;
        return (Map<Id, SObject>) o;
    }
    private static Map<Id, SObject> made() { return new Map<Id, SObject>{ one => new Account(Name = 'a') }; }
    private static String narrow(Object o) { return ' accounts ' + (o instanceof Map<Id, Account>) + ' records ' + (o instanceof Map<Id, SObject>); }
    private static String put(Map<Id, SObject> c) {
        String before = narrow(c);
        try { c.put(two, new Contact()); } catch (Exception e) { return 'size ' + c.size() + before + ' ' + e.getTypeName() + ': ' + e.getMessage(); }
        return 'size ' + c.size() + narrow(c);
    }
    private static String textAnswer() {
        return String.valueOf(wide()) + ' ' + String.valueOf(made());
    }
    @IsTest static void text() {
        String got;
        try { got = textAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String joinedAnswer() {
        return '' + wide() + ' ' + made();
    }
    @IsTest static void joined() {
        String got;
        try { got = joinedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String jsonAnswer() {
        return JSON.serialize(wide()) + ' ' + JSON.serialize(made());
    }
    @IsTest static void json() {
        String got;
        try { got = jsonAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String equalAnswer() {
        return 'wide first ' + (wide() == made()) + ' made first ' + (made() == wide()) + ' equals ' + wide().equals(made()) + ' ' + made().equals(wide()) + ' hash ' + (wide().hashCode() == made().hashCode());
    }
    @IsTest static void equal() {
        String got;
        try { got = equalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String objectTypeAnswer() {
        return wide().getSObjectType() + ' ' + made().getSObjectType();
    }
    @IsTest static void objectType() {
        String got;
        try { got = objectTypeAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String valuesTypeAnswer() {
        return wide().values().getSObjectType() + ' ' + made().values().getSObjectType();
    }
    @IsTest static void valuesType() {
        String got;
        try { got = valuesTypeAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String clonedTypeAnswer() {
        return wide().clone().getSObjectType() + ' ' + new Map<Id, SObject>(wide()).getSObjectType();
    }
    @IsTest static void clonedType() {
        String got;
        try { got = clonedTypeAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String valuesAddAnswer() {
        List<SObject> v = wide().values();
        v.add(new Contact());
        return 'size ' + v.size();
    }
    @IsTest static void valuesAdd() {
        String got;
        try { got = valuesAddAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String valuesIsAccountsAnswer() {
        Object v = wide().values(); Object p = made().values();
        return (v instanceof List<Account>) + ' ' + (p instanceof List<Account>);
    }
    @IsTest static void valuesIsAccounts() {
        String got;
        try { got = valuesIsAccountsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String madeValuesAddAnswer() {
        List<SObject> v = made().values();
        v.add(new Contact());
        return 'size ' + v.size();
    }
    @IsTest static void madeValuesAdd() {
        String got;
        try { got = madeValuesAddAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
