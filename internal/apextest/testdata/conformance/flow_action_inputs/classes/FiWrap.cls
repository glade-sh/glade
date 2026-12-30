public class FiWrap {
    public class Req { @InvocableVariable public Id fId; @InvocableVariable public String fString; @InvocableVariable public Integer fInteger; @InvocableVariable public Long fLong; @InvocableVariable public Decimal fDecimal; @InvocableVariable public Double fDouble; @InvocableVariable public Date fDate; @InvocableVariable public Datetime fDatetime; @InvocableVariable public Boolean fBoolean; @InvocableVariable public Account fAccount; @InvocableVariable public FiTrig__c fRecord; @InvocableVariable public List<Id> fIdList; @InvocableVariable public List<String> fStringList; @InvocableVariable public List<Account> fAccountList; }
    @InvocableMethod(label='FiWrap') public static void call(List<Req> reqs) { List<Object> l = new List<Object>(); for (Req r : reqs) l.add(text(r)); FiLog.calls.add('size ' + l.size() + (l.size() > 5 ? '' : ' {' + join(l) + '}')); }
    static String join(List<Object> l) { List<String> s = new List<String>(); for (Object o : l) s.add(String.valueOf(o)); return String.join(s, ' ; '); }
    public static String text(Req r) { if (r == null) return 'null request'; List<String> z = new List<String>();
        if (r.fId != null) z.add('fId ' + FiLog.show(r.fId));
        if (r.fString != null) z.add('fString ' + FiLog.show(r.fString));
        if (r.fInteger != null) z.add('fInteger ' + FiLog.show(r.fInteger));
        if (r.fLong != null) z.add('fLong ' + FiLog.show(r.fLong));
        if (r.fDecimal != null) z.add('fDecimal ' + FiLog.show(r.fDecimal));
        if (r.fDouble != null) z.add('fDouble ' + FiLog.show(r.fDouble));
        if (r.fDate != null) z.add('fDate ' + FiLog.show(r.fDate));
        if (r.fDatetime != null) z.add('fDatetime ' + FiLog.show(r.fDatetime));
        if (r.fBoolean != null) z.add('fBoolean ' + FiLog.show(r.fBoolean));
        if (r.fAccount != null) z.add('fAccount ' + FiLog.show(r.fAccount));
        if (r.fRecord != null) z.add('fRecord ' + FiLog.show(r.fRecord));
        if (r.fIdList != null) z.add('fIdList ' + FiLog.show(r.fIdList));
        if (r.fStringList != null) z.add('fStringList ' + FiLog.show(r.fStringList));
        if (r.fAccountList != null) z.add('fAccountList ' + FiLog.show(r.fAccountList));
        return z.isEmpty() ? 'all fields null' : String.join(z, ', '); }
}
