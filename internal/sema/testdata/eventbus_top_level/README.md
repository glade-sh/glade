# Top-level EventBus capture

Run each stage in a clean scratch org at source and request API 62.0, then repeat at 67.0. Use matching ApexClass metadata versions for every class.

1. Deploy the [Evt__e platform event](../../../apextest/testdata/conformance/event_trigger_parent_visibility/project/force-app/main/default/objects/Evt__e/Evt__e.object-meta.xml), then deploy `EventBus.cls` alone. Record deployment success or the exact compiler diagnostic.
2. If the class deploys, deploy `Other.cls` and execute `System.debug(Other.observe());`. Record the diagnostic or the returned string. The custom publisher returns null. A successful platform publish returns a Database.SaveResult.
3. With the same top-level class present, independently deploy `ContextProbe.cls` and execute `System.debug(ContextProbe.observe());`. Record the diagnostic or the returned Boolean.
