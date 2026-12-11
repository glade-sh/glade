@IsTest private without sharing class G2P593QueryVVersion {
    @TestSetup static void setupReader() {
        QuillFixture.createReader();

    }
    @IsTest static void probe() {
        User reader = QuillFixture.reader();
        QuillFixture.seed(reader.Id);

        Map<String,String> vals = new Map<String,String>();
        System.runAs(reader) {
            QuillFixture.verifyReader();
            try { vals.put('legacy', G2P593HelperVVersion.read()); } catch (Exception err) { vals.put('legacy', err.getTypeName() + ': ' + err.getMessage()); }

        }

        System.assert(false, 'G2P|' + JSON.serialize(vals));
    }
}
