public class SELF { public Boolean outerf = FramePrefs__c.getOrgDefaults() == null; public Boolean outerb; { outerb = FramePrefs__c.getOrgDefaults() == null; }
public PARENT first = new PARENT(); public PARENT second;
{ second = new PARENT(); }
public String nestedBits() { return (outerf ? '1' : '0')+(outerb ? '1' : '0') + first.baseBits() + second.baseBits(); }
}
