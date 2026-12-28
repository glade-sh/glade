@IsTest private class DoubleToDecimalScalar {
    @IsTest static void finite() {
        Decimal y = 7;
        String observed = 'input';
        try {
            Double x = Double.valueOf('2.5');
            observed = 'write';
            y = x;
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + y);
    }
    @IsTest static void largeValue() {
        Decimal y = 7;
        String observed = 'input';
        try {
            Double x = Double.valueOf('1e400');
            observed = 'write';
            y = x;
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + y);
    }
    @IsTest static void infiniteValue() {
        Decimal y = 7;
        String observed = 'input';
        try {
            Double x = Double.valueOf('Infinity');
            observed = 'write';
            y = x;
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + y);
    }
    @IsTest static void nanValue() {
        Decimal y = 7;
        String observed = 'input';
        try {
            Double x = Double.valueOf('NaN');
            observed = 'write';
            y = x;
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + y);
    }
    @IsTest static void zeroRatio() {
        Decimal y = 7;
        String observed = 'input';
        try {
            Double x = 0.0 / 0;
            observed = 'write';
            y = x;
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + y);
    }
}
