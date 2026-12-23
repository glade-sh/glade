@IsTest
private class PtrStatementsHigh {
    @IsTest static void probe() {
        System.assertEquals('D:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsProduct2Serialized,ShipmentStatus,Product2TransferRecordMode;D:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsProduct2Serialized,ShipmentStatus,Product2TransferRecordMode;D:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsProduct2Serialized,ShipmentStatus,Product2TransferRecordMode;D:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsProduct2Serialized,ShipmentStatus,Product2TransferRecordMode;ok;D:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsProduct2Serialized,ShipmentStatus,Product2TransferRecordMode;F:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsProduct2Serialized,ShipmentStatus,Product2TransferRecordMode', PtrBodies.statements());
    }
}
