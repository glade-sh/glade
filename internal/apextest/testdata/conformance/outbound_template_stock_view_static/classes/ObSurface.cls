public with sharing class ObSurface {
    public OutboundEngagementTmplView one;
    public List<OutboundEngagementTmplView> many { get; set; }
    public static List<OutboundEngagementTmplView> all() { return [SELECT Id FROM OutboundEngagementTmplView]; }
    public static Integer total(List<OutboundEngagementTmplView> rows) { return rows.size(); }
    public static String kind(OutboundEngagementTmplView v) { return 'view'; }
    public static String kind(Account v) { return 'account'; }
    public class Box { public Map<Id, OutboundEngagementTmplView> rows = new Map<Id, OutboundEngagementTmplView>(); }
}
