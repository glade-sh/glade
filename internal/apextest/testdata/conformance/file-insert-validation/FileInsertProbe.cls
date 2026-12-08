@IsTest private class FileInsertProbe {
    @IsTest static void missingSource() {
        ContentVersion file = makeFile();
        insert file;
        try {
            insert new ContentVersion(Title = 'Missing source', FirstPublishLocationId = null);
            System.assert(false, 'missing source accepted');
        } catch (DmlException err) {
            observe(err);
        }
    }

    @IsTest static void missingVersion() {
        ContentVersion file = makeFile();
        insert file;
        insert new ContentDistribution(Name = 'Delivery', ContentVersionId = file.Id);
        try {
            insert new ContentDistribution(Name = 'Missing version', ContentVersionId = null);
            System.assert(false, 'missing version accepted');
        } catch (DmlException err) {
            observe(err);
        }
    }

    @IsTest static void missingImageNameAndTitle() {
        insert new Image(Name = 'Image', Title = 'Image', Url = 'https://example.invalid/image.png');
        try {
            insert new Image();
            System.assert(false, 'image without name and title accepted');
        } catch (DmlException err) {
            observe(err);
        }
    }

    private static ContentVersion makeFile() {
        return new ContentVersion(Title = 'File', PathOnClient = 'file.txt', VersionData = Blob.valueOf('contents'));
    }

    private static void observe(DmlException err) {
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(new Map<String, Object>{
            'statusCode' => String.valueOf(err.getDmlType(0)),
            'message' => err.getDmlMessage(0),
            'fields' => err.getDmlFieldNames(0)
        }));
    }
}
