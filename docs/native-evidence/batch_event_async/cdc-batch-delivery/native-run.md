# Explicit batch change-event delivery

A Developer scratch org executed the three saved test methods at every source API from 50.0 through 68.0 on 2026-12-02. A single Metadata API 68 deployment ran the versioned classes with RunSpecifiedTests. All 57 methods emitted their observation assertions and the deploy reported zero component failures.

Each version used a separate class, trigger and source entity. The project retains the API 62 source. For the capture, V62 in the component names and references was replaced by V50 through V68, and the corresponding Apex class and trigger metadata used that API. All versions wrote the same G3CdcWrite__c field and stored the stage observations on Account.

The explicitBatch method calls Test.getEventBus().deliver() from a batch execute. The directExplicit control calls deliver from the test method. The stopTimeBatch control leaves delivery to Test.stopTest(). Each records the user type, equality with the publishing user's ID, and the result of a USER_MODE custom-field insert. The table preserves the complete assertion message.
