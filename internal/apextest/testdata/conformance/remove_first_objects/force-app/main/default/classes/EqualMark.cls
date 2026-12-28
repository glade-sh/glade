public class EqualMark {
    @AuraEnabled public String label;
    @AuraEnabled public Integer code;
    @AuraEnabled public ChildMark child;
    public static Integer calls = 0;
    public Boolean equals(Object other) {
        calls++;
        return other instanceof EqualMark && code == ((EqualMark)other).code;
    }
    public Integer hashCode() { return code; }
}
