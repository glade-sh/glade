public class SELF {
public static Boolean methodRead() { return FramePrefs__c.getOrgDefaults() == null; }
public Boolean prop { get {return FramePrefs__c.getOrgDefaults() == null;} set {setterResult = FramePrefs__c.getOrgDefaults() == null;} }
public Boolean setterResult;
public static Boolean sf = FramePrefs__c.getOrgDefaults() == null;
public static Boolean sb;
static { sb = FramePrefs__c.getOrgDefaults() == null; }
public Boolean memberf = FramePrefs__c.getOrgDefaults() == null; public Boolean memberb; { memberb = FramePrefs__c.getOrgDefaults() == null; }
public Boolean ctorResult;
public SELF() { ctorResult = FramePrefs__c.getOrgDefaults() == null; }
public static String shape() {
    SELF a = new SELF(); a.prop = false;
    return (methodRead() ? '1' : '0') + (a.prop ? '1' : '0') + (a.setterResult ? '1' : '0') + (sf ? '1' : '0') + (sb ? '1' : '0') + (a.ctorResult ? '1' : '0') + (a.memberf ? '1' : '0') + (a.memberb ? '1' : '0');
}
public static String chain() {
    try { String v = FramePrefs__c.getOrgDefaults().Value__c; return v == null ? 'NULL_FIELD' : v; }
    catch (Exception e) { return e.getTypeName() + '|' + e.getMessage(); }
}
}
