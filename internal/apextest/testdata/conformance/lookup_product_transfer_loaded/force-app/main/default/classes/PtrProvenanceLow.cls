@IsTest
private class PtrProvenanceLow {
    @IsTest static void probe() {
        System.assertEquals('ok;ok;ok;ok;D:INVALID_FIELD_FOR_INSERT_UPDATE:ShipmentStatus', PtrBodies.provenance());
    }
}
