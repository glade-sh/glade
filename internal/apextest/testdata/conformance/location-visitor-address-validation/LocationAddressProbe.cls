@IsTest private class LocationAddressProbe {
    @IsTest static void addressBelongsToDifferentLocation() {
        Schema.Location parent = new Schema.Location(Name = 'Existing location');
        insert parent;
        Schema.Address address = new Schema.Address(ParentId = parent.Id, Street = 'Synthetic Street');
        insert address;
        parent.VisitorAddressId = address.Id;
        update parent;

        Schema.Location otherLocation = new Schema.Location(Name = 'Other location', VisitorAddressId = address.Id);
        observe(Database.insert(otherLocation, false), true);
    }

    private static void observe(Database.SaveResult result, Boolean includeFields) {
        Map<String, Object> observation = new Map<String, Object>();
        if (!result.isSuccess()) {
            Database.Error err = result.getErrors()[0];
            observation.put('statusCode', String.valueOf(err.getStatusCode()));
            observation.put('message', err.getMessage());
            if (includeFields) {
                observation.put('fields', err.getFields());
            }
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(observation));
    }
}
