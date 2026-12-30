trigger WmItemTrigger on WmItem__c (before update, after update) {
    String s = Trigger.isBefore ? 'b' : 'a'; for (WmItem__c i : Trigger.new) s += ' ' + i.Name + '=' + i.Mode__c + '/' + i.Code__c; WmLog.add(s);
    if (Trigger.isAfter && WmLog.mid != null) for (WmItem__c i : Trigger.new) if (i.Code__c == 'X') { Id mid = WmLog.mid; WmLog.mid = null; update new WmItem__c(Id = mid, Mode__c = 'log'); }
}
