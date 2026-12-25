@IsTest
private class OrdT {
    static List<Account> rows = new List<Account>();
    static void make(String order, Boolean oneByOne) {
        for (String d : order.split('')) {
            rows.add(new Account(Name = 'same', Description = d));
        }
        if (oneByOne) {
            for (Account a : rows) {
                insert a;
            }
        } else {
            insert rows;
        }
    }
    static String run(String flowName) {
        try {
            Flow.Interview i = Flow.Interview.createInterview(flowName, new Map<String, Object>());
            i.start();
            return flowName.startsWith('First') || flowName.startsWith('Every') ? String.valueOf(i.getVariableValue('seen')) : 'done';
        } catch (Exception e) {
            return e.getTypeName() + ' ' + e.getMessage();
        }
    }
    static String reads() {
        String seen = '';
        for (Account a : [SELECT Description FROM Account WHERE Name = 'same']) {
            seen += a.Description;
        }
        String answer = '\nSOQL without ORDER BY: ' + seen;
        seen = '';
        for (Account a : [SELECT Description FROM Account WHERE Name = 'same' ORDER BY Id]) {
            seen += a.Description;
        }
        answer += '\nSOQL ORDER BY Id: ' + seen;
        for (String name : new List<String>{ 'First', 'First_By_Name', 'First_By_Name_Down', 'Every', 'Every_By_Name', 'Every_By_Name_Down', 'Every_Backwards' }) {
            answer += '\n' + name + ': ' + run(name);
        }
        return answer;
    }
    @IsTest
    static void inOneList() {
        make('31524', false);
        System.assert(false, 'ROWS' + reads());
    }
    @IsTest
    static void otherOrder() {
        make('54321', false);
        System.assert(false, 'ROWS' + reads());
    }
    @IsTest
    static void oneByOne() {
        make('31524', true);
        System.assert(false, 'ROWS' + reads());
    }
    @IsTest
    static void thirdUpdated() {
        make('31524', false);
        rows[2].Site = 'later';
        update rows[2];
        System.assert(false, 'ROWS' + reads());
    }
    @IsTest
    static void firstUpdated() {
        make('31524', false);
        rows[0].Site = 'later';
        update rows[0];
        System.assert(false, 'ROWS' + reads());
    }
    @IsTest
    static void renamedToSame() {
        make('31524', false);
        Account late = new Account(Name = 'other', Description = '6');
        insert late;
        rows.clear();
        make('78', false);
        late.Name = 'same';
        update late;
        System.assert(false, 'ROWS' + reads());
    }
    @IsTest
    static void deletedAndBack() {
        make('31524', false);
        delete rows[1];
        undelete rows[1];
        System.assert(false, 'ROWS' + reads());
    }
    static void saved(String flowName) {
        OrdLog.active = true;
        Integer statements = Limits.getDmlStatements();
        Integer dmlRows = Limits.getDmlRows();
        String came = run(flowName);
        System.assert(false, 'ROWS\nflow: ' + came + '\ntrigger calls: ' + String.join(OrdLog.calls, '; ') + '\nstatements: ' + (Limits.getDmlStatements() - statements) + ' rows ' + (Limits.getDmlRows() - dmlRows));
    }
    @IsTest
    static void updateInOneList() {
        make('31524', false);
        saved('Update_Same');
    }
    @IsTest
    static void updateOneByOne() {
        make('31524', true);
        saved('Update_Same');
    }
    @IsTest
    static void updateAfterUpdate() {
        make('31524', false);
        rows[2].Site = 'later';
        update rows[2];
        saved('Update_Same');
    }
    @IsTest
    static void deleteInOneList() {
        make('31524', false);
        saved('Delete_Same');
    }
    @IsTest
    static void deleteAfterUpdate() {
        make('31524', false);
        rows[2].Site = 'later';
        update rows[2];
        saved('Delete_Same');
    }
    static void many() {
        for (Integer i = 0; i < 201; i++) {
            rows.add(new Account(Name = 'same', Description = 'd'));
        }
        insert rows;
    }
    @IsTest
    static void updateMany() {
        many();
        saved('Update_Same');
    }
    @IsTest
    static void deleteMany() {
        many();
        saved('Delete_Same');
    }
}
