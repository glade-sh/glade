@IsTest
private class DlnT {
    @IsTest
    static void picklistValuesNameClear() {
        String rows = 'ROWS';
        Schema.DescribeFieldResult d = Account.Industry.getDescribe();
        List<Schema.PicklistEntry> l = d.picklistValues;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.picklistValues === d.picklistValues) + ', by name and by getter ' + (d.picklistValues === d.getPicklistValues());
        String thrown = 'none';
        try {
            l.clear();
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.PicklistEntry> again = d.picklistValues;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getPicklistValues();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().picklistValues;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().getPicklistValues();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void picklistValuesNameRemove() {
        String rows = 'ROWS';
        Schema.DescribeFieldResult d = Account.Industry.getDescribe();
        List<Schema.PicklistEntry> l = d.picklistValues;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.picklistValues === d.picklistValues) + ', by name and by getter ' + (d.picklistValues === d.getPicklistValues());
        String thrown = 'none';
        try {
            l.remove(0);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.PicklistEntry> again = d.picklistValues;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getPicklistValues();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().picklistValues;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().getPicklistValues();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void picklistValuesNameSetNull() {
        String rows = 'ROWS';
        Schema.DescribeFieldResult d = Account.Industry.getDescribe();
        List<Schema.PicklistEntry> l = d.picklistValues;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.picklistValues === d.picklistValues) + ', by name and by getter ' + (d.picklistValues === d.getPicklistValues());
        String thrown = 'none';
        try {
            l.set(0, null);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.PicklistEntry> again = d.picklistValues;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getPicklistValues();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().picklistValues;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().getPicklistValues();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void picklistValuesNameAdd() {
        String rows = 'ROWS';
        Schema.DescribeFieldResult d = Account.Industry.getDescribe();
        List<Schema.PicklistEntry> l = d.picklistValues;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.picklistValues === d.picklistValues) + ', by name and by getter ' + (d.picklistValues === d.getPicklistValues());
        String thrown = 'none';
        try {
            l.add(l[0]);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.PicklistEntry> again = d.picklistValues;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getPicklistValues();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().picklistValues;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().getPicklistValues();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void picklistValuesNameIndex() {
        String rows = 'ROWS';
        Schema.DescribeFieldResult d = Account.Industry.getDescribe();
        List<Schema.PicklistEntry> l = d.picklistValues;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.picklistValues === d.picklistValues) + ', by name and by getter ' + (d.picklistValues === d.getPicklistValues());
        String thrown = 'none';
        try {
            l[0] = null;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.PicklistEntry> again = d.picklistValues;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getPicklistValues();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().picklistValues;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().getPicklistValues();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void picklistValuesGetterClear() {
        String rows = 'ROWS';
        Schema.DescribeFieldResult d = Account.Industry.getDescribe();
        List<Schema.PicklistEntry> l = d.getPicklistValues();
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.getPicklistValues() === d.getPicklistValues()) + ', by name and by getter ' + (d.picklistValues === d.getPicklistValues());
        String thrown = 'none';
        try {
            l.clear();
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.PicklistEntry> again = d.picklistValues;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getPicklistValues();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().picklistValues;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().getPicklistValues();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void picklistValuesGetterRemove() {
        String rows = 'ROWS';
        Schema.DescribeFieldResult d = Account.Industry.getDescribe();
        List<Schema.PicklistEntry> l = d.getPicklistValues();
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.getPicklistValues() === d.getPicklistValues()) + ', by name and by getter ' + (d.picklistValues === d.getPicklistValues());
        String thrown = 'none';
        try {
            l.remove(0);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.PicklistEntry> again = d.picklistValues;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getPicklistValues();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().picklistValues;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().getPicklistValues();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void picklistValuesGetterSetNull() {
        String rows = 'ROWS';
        Schema.DescribeFieldResult d = Account.Industry.getDescribe();
        List<Schema.PicklistEntry> l = d.getPicklistValues();
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.getPicklistValues() === d.getPicklistValues()) + ', by name and by getter ' + (d.picklistValues === d.getPicklistValues());
        String thrown = 'none';
        try {
            l.set(0, null);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.PicklistEntry> again = d.picklistValues;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getPicklistValues();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().picklistValues;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.Industry.getDescribe().getPicklistValues();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void childRelationshipsNameClear() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.ChildRelationship> l = d.childRelationships;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.childRelationships === d.childRelationships) + ', by name and by getter ' + (d.childRelationships === d.getChildRelationships());
        String thrown = 'none';
        try {
            l.clear();
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.ChildRelationship> again = d.childRelationships;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getChildRelationships();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().childRelationships;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getChildRelationships();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void childRelationshipsNameRemove() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.ChildRelationship> l = d.childRelationships;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.childRelationships === d.childRelationships) + ', by name and by getter ' + (d.childRelationships === d.getChildRelationships());
        String thrown = 'none';
        try {
            l.remove(0);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.ChildRelationship> again = d.childRelationships;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getChildRelationships();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().childRelationships;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getChildRelationships();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void childRelationshipsNameSetNull() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.ChildRelationship> l = d.childRelationships;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.childRelationships === d.childRelationships) + ', by name and by getter ' + (d.childRelationships === d.getChildRelationships());
        String thrown = 'none';
        try {
            l.set(0, null);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.ChildRelationship> again = d.childRelationships;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getChildRelationships();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().childRelationships;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getChildRelationships();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void childRelationshipsNameAdd() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.ChildRelationship> l = d.childRelationships;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.childRelationships === d.childRelationships) + ', by name and by getter ' + (d.childRelationships === d.getChildRelationships());
        String thrown = 'none';
        try {
            l.add(l[0]);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.ChildRelationship> again = d.childRelationships;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getChildRelationships();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().childRelationships;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getChildRelationships();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void childRelationshipsNameIndex() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.ChildRelationship> l = d.childRelationships;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.childRelationships === d.childRelationships) + ', by name and by getter ' + (d.childRelationships === d.getChildRelationships());
        String thrown = 'none';
        try {
            l[0] = null;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.ChildRelationship> again = d.childRelationships;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getChildRelationships();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().childRelationships;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getChildRelationships();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void childRelationshipsGetterClear() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.ChildRelationship> l = d.getChildRelationships();
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.getChildRelationships() === d.getChildRelationships()) + ', by name and by getter ' + (d.childRelationships === d.getChildRelationships());
        String thrown = 'none';
        try {
            l.clear();
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.ChildRelationship> again = d.childRelationships;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getChildRelationships();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().childRelationships;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getChildRelationships();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void childRelationshipsGetterRemove() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.ChildRelationship> l = d.getChildRelationships();
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.getChildRelationships() === d.getChildRelationships()) + ', by name and by getter ' + (d.childRelationships === d.getChildRelationships());
        String thrown = 'none';
        try {
            l.remove(0);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.ChildRelationship> again = d.childRelationships;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getChildRelationships();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().childRelationships;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getChildRelationships();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void childRelationshipsGetterSetNull() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.ChildRelationship> l = d.getChildRelationships();
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.getChildRelationships() === d.getChildRelationships()) + ', by name and by getter ' + (d.childRelationships === d.getChildRelationships());
        String thrown = 'none';
        try {
            l.set(0, null);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.ChildRelationship> again = d.childRelationships;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getChildRelationships();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().childRelationships;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getChildRelationships();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void recordTypeInfosNameClear() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.RecordTypeInfo> l = d.recordTypeInfos;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.recordTypeInfos === d.recordTypeInfos) + ', by name and by getter ' + (d.recordTypeInfos === d.getRecordTypeInfos());
        String thrown = 'none';
        try {
            l.clear();
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.RecordTypeInfo> again = d.recordTypeInfos;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getRecordTypeInfos();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().recordTypeInfos;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getRecordTypeInfos();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void recordTypeInfosNameRemove() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.RecordTypeInfo> l = d.recordTypeInfos;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.recordTypeInfos === d.recordTypeInfos) + ', by name and by getter ' + (d.recordTypeInfos === d.getRecordTypeInfos());
        String thrown = 'none';
        try {
            l.remove(0);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.RecordTypeInfo> again = d.recordTypeInfos;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getRecordTypeInfos();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().recordTypeInfos;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getRecordTypeInfos();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void recordTypeInfosNameSetNull() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.RecordTypeInfo> l = d.recordTypeInfos;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.recordTypeInfos === d.recordTypeInfos) + ', by name and by getter ' + (d.recordTypeInfos === d.getRecordTypeInfos());
        String thrown = 'none';
        try {
            l.set(0, null);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.RecordTypeInfo> again = d.recordTypeInfos;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getRecordTypeInfos();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().recordTypeInfos;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getRecordTypeInfos();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void recordTypeInfosNameAdd() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.RecordTypeInfo> l = d.recordTypeInfos;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.recordTypeInfos === d.recordTypeInfos) + ', by name and by getter ' + (d.recordTypeInfos === d.getRecordTypeInfos());
        String thrown = 'none';
        try {
            l.add(l[0]);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.RecordTypeInfo> again = d.recordTypeInfos;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getRecordTypeInfos();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().recordTypeInfos;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getRecordTypeInfos();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void recordTypeInfosNameIndex() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.RecordTypeInfo> l = d.recordTypeInfos;
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.recordTypeInfos === d.recordTypeInfos) + ', by name and by getter ' + (d.recordTypeInfos === d.getRecordTypeInfos());
        String thrown = 'none';
        try {
            l[0] = null;
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.RecordTypeInfo> again = d.recordTypeInfos;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getRecordTypeInfos();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().recordTypeInfos;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getRecordTypeInfos();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void recordTypeInfosGetterClear() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.RecordTypeInfo> l = d.getRecordTypeInfos();
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.getRecordTypeInfos() === d.getRecordTypeInfos()) + ', by name and by getter ' + (d.recordTypeInfos === d.getRecordTypeInfos());
        String thrown = 'none';
        try {
            l.clear();
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.RecordTypeInfo> again = d.recordTypeInfos;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getRecordTypeInfos();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().recordTypeInfos;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getRecordTypeInfos();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void recordTypeInfosGetterRemove() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.RecordTypeInfo> l = d.getRecordTypeInfos();
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.getRecordTypeInfos() === d.getRecordTypeInfos()) + ', by name and by getter ' + (d.recordTypeInfos === d.getRecordTypeInfos());
        String thrown = 'none';
        try {
            l.remove(0);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.RecordTypeInfo> again = d.recordTypeInfos;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getRecordTypeInfos();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().recordTypeInfos;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getRecordTypeInfos();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
    @IsTest
    static void recordTypeInfosGetterSetNull() {
        String rows = 'ROWS';
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        List<Schema.RecordTypeInfo> l = d.getRecordTypeInfos();
        Integer size = l.size();
        rows += '\ntwo reads one list: ' + (d.getRecordTypeInfos() === d.getRecordTypeInfos()) + ', by name and by getter ' + (d.recordTypeInfos === d.getRecordTypeInfos());
        String thrown = 'none';
        try {
            l.set(0, null);
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nthrown: ' + thrown;
        rows += '\nthe list: ' + (l.isEmpty() ? 'empty' : (l.size() - size) + ', first ' + (l[0] == null ? 'null' : 'there'));
        List<Schema.RecordTypeInfo> again = d.recordTypeInfos;
        rows += '\nthe same result, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = d.getRecordTypeInfos();
        rows += '\nthe same result, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().recordTypeInfos;
        rows += '\na later describe, by name: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        again = Account.SObjectType.getDescribe().getRecordTypeInfos();
        rows += '\na later describe, getter: ' + (again.isEmpty() ? 'empty' : (again.size() - size) + ', first ' + (again[0] == null ? 'null' : 'there'));
        System.assert(false, rows);
    }
}
