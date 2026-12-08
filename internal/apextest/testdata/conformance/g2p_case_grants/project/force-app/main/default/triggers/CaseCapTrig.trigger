trigger CaseCapTrig on Case (before insert, after insert) { if (Trigger.isBefore) { CapState.ran++; } }
