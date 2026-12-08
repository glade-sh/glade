@IsTest private class LineProductTest {
    @IsTest static void compareRows() {
        System.assert(false, 'CAPTURE|' + JSON.serialize(LineProductProbe.run(Test.getStandardPricebookId())));
    }
}
