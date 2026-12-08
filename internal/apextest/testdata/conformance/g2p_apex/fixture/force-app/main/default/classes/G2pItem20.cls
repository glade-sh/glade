public class G2pItem20 {
public Boolean innerF = G2pPrefs__c.getOrgDefaults() == null; public Boolean innerB; { innerB = G2pPrefs__c.getOrgDefaults() == null; } public String pair() { return G2pUtil.bit(this.innerF) + G2pUtil.bit(this.innerB); }
}
