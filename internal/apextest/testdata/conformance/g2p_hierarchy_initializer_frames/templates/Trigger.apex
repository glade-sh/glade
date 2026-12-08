trigger SELF on Account (before insert) {
for (Account row : Trigger.new) { if (row.Name == 'SELF') row.Description = String.valueOf(FramePrefs__c.getOrgDefaults() == null); }
}
