public class UsbS {
    String level;
    UsbOther usbOther;
    String plain;
    Account account;
    public enum Level { LOW }
    static void run() {
        // open: Object a = level;
        // open: Object b = plain;
        // open: level = 'x';
        Object c = level.length();
        // open: Object d = plain.length();
        // open: Object e = usbOther;
        Object f = usbOther.inst;
        usbOther.inst = 'x';
        UsbOther.FOO = 'z';
        Object g = account.Name;
        Object h = Account.SObjectType;
        // open: Object i = account;
        // open: System.debug(level);
        // open: account.Name = 'x';
        // open: String j = plain + level;
        // open: if (level == null) { }
        // open: Object k = new List<Object>{ level, Level.LOW };
        Object l = [SELECT Id FROM Account WHERE Name = :level];
        Object m = [SELECT Id FROM Account WHERE Name = :UsbOther.FOO];
        Object n = usbOther.nope;
        Object o = Level.NOPE;
        // open: Object p = account.Name.length();
        Object q = Account.Name.getDescribe();
        switch on Level.LOW { when LOW { } }
        Object r = UsbOther.class;
        Object s = (Level) Level.LOW;
    }
}
