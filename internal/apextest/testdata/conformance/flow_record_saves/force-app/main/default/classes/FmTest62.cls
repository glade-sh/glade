@IsTest private class FmTest62 {
    static void go(String k, Integer n) {
        List<FmTrig__c> l = new List<FmTrig__c>(); for (Integer i = 1; i <= n; i++) l.add(new FmTrig__c(Name = 'r' + i, Kind__c = k));
        Integer s = Limits.getDmlStatements(), w = Limits.getDmlRows(), q = Limits.getQueries(); String e = 'saved'; try { insert l; } catch (Exception x) { e = 'REFUSED ' + x.getMessage(); }
        s = Limits.getDmlStatements() - s; w = Limits.getDmlRows() - w; q = Limits.getQueries() - q;
        List<String> r = new List<String>(); for (FmTrig__c x : [SELECT Name, A__c, B__c, Runs__c FROM FmTrig__c ORDER BY Name]) r.add(x.Name + ' A=' + x.A__c + ' B=' + x.B__c + ' Runs=' + x.Runs__c);
        List<String> c = new List<String>(); for (FmKid__c x : [SELECT Name, Seen__c FROM FmKid__c ORDER BY Name]) c.add(x.Name + ' saw B=' + x.Seen__c);
        System.assert(false, 'OBS ' + e + ' | ' + String.join(r, ', ') + ' | before update runs ' + FmLog.before + ', after ' + FmLog.after + ' ' + String.join(FmLog.runs, ' ') + ' | DML statements ' + s + ', rows ' + w + ', queries ' + q + ' | children ' + (c.isEmpty() ? 'none' : String.join(c, ', ')));
    }
    @IsTest static void f1_62_n1() { go('f1_62', 1); }
    @IsTest static void f1_62_n3() { go('f1_62', 3); }
    @IsTest static void f2_62_n1() { go('f2_62', 1); }
    @IsTest static void f2_62_n3() { go('f2_62', 3); }
    @IsTest static void f3_62_n1() { go('f3_62', 1); }
    @IsTest static void f3_62_n3() { go('f3_62', 3); }
    @IsTest static void f4_62_n1() { go('f4_62', 1); }
    @IsTest static void f4_62_n3() { go('f4_62', 3); }
    @IsTest static void f5holds_62_n1() { go('f5holds_62', 1); }
    @IsTest static void f5holds_62_n3() { go('f5holds_62', 3); }
    @IsTest static void f5not_62_n1() { go('f5not_62', 1); }
    @IsTest static void f5not_62_n3() { go('f5not_62', 3); }
    @IsTest static void f6_62_n1() { go('f6_62', 1); }
    @IsTest static void f6_62_n3() { go('f6_62', 3); }
    @IsTest static void assignOnly_62_n1() { go('assignOnly_62', 1); }
    @IsTest static void assignOnly_62_n3() { go('assignOnly_62', 3); }
    @IsTest static void saveOnly_62_n1() { go('saveOnly_62', 1); }
    @IsTest static void saveOnly_62_n3() { go('saveOnly_62', 3); }
    @IsTest static void notOnly_62_n1() { go('notOnly_62', 1); }
    @IsTest static void notOnly_62_n3() { go('notOnly_62', 3); }
    @IsTest static void f3holds_62_n1() { go('f3holds_62', 1); }
    @IsTest static void f3holds_62_n3() { go('f3holds_62', 3); }
    @IsTest static void f4holds_62_n1() { go('f4holds_62', 1); }
    @IsTest static void f4holds_62_n3() { go('f4holds_62', 3); }
    @IsTest static void f5holdsGet_62_n1() { go('f5holdsGet_62', 1); }
    @IsTest static void f5holdsGet_62_n3() { go('f5holdsGet_62', 3); }
    @IsTest static void f5notGet_62_n1() { go('f5notGet_62', 1); }
    @IsTest static void f5notGet_62_n3() { go('f5notGet_62', 3); }
    @IsTest static void f6get_62_n1() { go('f6get_62', 1); }
    @IsTest static void f6get_62_n3() { go('f6get_62', 3); }
    @IsTest static void f5x_62_n1() { go('f5x_62', 1); }
    @IsTest static void f5x_62_n3() { go('f5x_62', 3); }
    @IsTest static void f1r_62_n1() { go('f1r_62', 1); }
    @IsTest static void f1r_62_n3() { go('f1r_62', 3); }
    @IsTest static void f5r_62_n1() { go('f5r_62', 1); }
    @IsTest static void f5r_62_n3() { go('f5r_62', 3); }
    @IsTest static void base_62_n1() { go('base_62', 1); }
    @IsTest static void base_62_n3() { go('base_62', 3); }
}
