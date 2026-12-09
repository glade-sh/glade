@IsTest
private without sharing class NbG3P30CountVERSION {
    @IsTest static void probe() {
        String result;
        try {
            NbG3P30CountVERSIONWork.seed();
            Integer count = NbG3P30CountVERSIONWork.open().getNumRecords();
            result = 'count=' + count + ';page=' + JSON.serialize(NbG3P30CountVERSIONWork.allNames(NbG3P30CountVERSIONWork.open(), 'Name'));
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        System.assert(false, 'G3OUT=' + result);
    }
}
