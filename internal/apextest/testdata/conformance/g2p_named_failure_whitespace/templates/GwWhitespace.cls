@IsTest
private class GwWhitespace {
    class ProbeException extends Exception {}

    @IsTest static void assertion() { System.assert(false, '  assertion  '); }
    @IsTest static void customFailure() { throw new ProbeException('  custom  '); }
    @IsTest static void manualDml() { throw new DmlException('  manual  '); }
    @IsTest static void allSpaces() { throw new DmlException('    '); }
    @IsTest static void mixedTail() { throw new DmlException('  mixed \t  \t  '); }
    @IsTest static void tabAtEnd() { throw new DmlException('  tab  \t'); }
    @IsTest static void longFailure() {
        System.assert(false, 'x'.repeat(3957) + ' ' + 'y'.repeat(123) + '  ');
    }
    @IsTest static void triggerFailure() { insert new Account(Name = 'Gw trigger reject'); }
    @IsTest static void triggerPass() { insert new Account(Name = 'Gw trigger accept'); }
    @IsTest static void rawMessage() {
        try {
            throw new DmlException('  raw \t  ');
        } catch (DmlException e) {
            System.assertEquals('  raw \t  ', e.getMessage());
        }
    }
}
