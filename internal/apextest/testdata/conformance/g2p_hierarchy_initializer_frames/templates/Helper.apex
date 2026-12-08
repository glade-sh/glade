trigger SELF on Account (before insert) {
private Boolean lookup() { return FramePrefs__c.getOrgDefaults() == null; }
for (Account row : Trigger.new) { if (row.Name == 'SELF') row.Description = String.valueOf(lookup()); }
}
