@IsTest
private class PtrExplicitHigh {
    @IsTest static void probe() {
        System.assertEquals('D:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsProduct2Serialized,Product2TransferRecordMode;D:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsProduct2Serialized,Product2TransferRecordMode;D:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsProduct2Serialized,ShipmentStatus;D:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsProduct2Serialized,ShipmentStatus;D:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:ShipmentStatus,Product2TransferRecordMode', PtrBodies.explicit());
    }
}
