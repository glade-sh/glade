@IsTest
private class PtrExplicitLow {
    @IsTest static void probe() {
        System.assertEquals('ok;D:INVALID_FIELD_FOR_INSERT_UPDATE:ShipmentStatus;ok;ok;ok', PtrBodies.explicit());
    }
}
