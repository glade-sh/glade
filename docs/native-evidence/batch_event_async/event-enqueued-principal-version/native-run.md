# Subscriber and job principals after event delivery

On 2026-11-28 a Salesforce Developer scratch org ran saved tests with the classes and triggers compiled at source APIs 51.0 through 57.0. The joint deployment used the batch event and change data capture projects. Omitting BeCdcTrig, EvtSubTrigger, and the optional CDC channel member left one trigger per tested event.

During the test window, `BeProbeTest.d_pe_batch` explicitly delivered Evt__e with `Test.getEventBus().deliver()`. The class ran with `sf apex run test --synchronous --tests BeProbeTest.d_pe_batch`. Its tagged assertion recorded the subscriber and job principals and USER_MODE outcomes. `CdcProbeTest.cdcDeliverEnabled` enabled change data capture and explicitly delivered Cdc__ChangeEvent. Both tests also ran at source API 65.0 as boundary controls.

[Captured rows](../../../../internal/apextest/testdata/conformance/batch_event_async/event-enqueued-principal-version/org.tsv)
