@IsTest private class DoubleToDecimalPut {
    @IsTest static void finite() {
        Map<String,Decimal> m = new Map<String,Decimal>();
        String observed = 'input';
        try {
            Double x = Double.valueOf('2.5');
            observed = 'write';
            m.put('k', x);
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + m.size());
    }
    @IsTest static void largeValue() {
        Map<String,Decimal> m = new Map<String,Decimal>();
        String observed = 'input';
        try {
            Double x = Double.valueOf('1e400');
            observed = 'write';
            m.put('k', x);
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + m.size());
    }
    @IsTest static void infiniteValue() {
        Map<String,Decimal> m = new Map<String,Decimal>();
        String observed = 'input';
        try {
            Double x = Double.valueOf('Infinity');
            observed = 'write';
            m.put('k', x);
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + m.size());
    }
    @IsTest static void nanValue() {
        Map<String,Decimal> m = new Map<String,Decimal>();
        String observed = 'input';
        try {
            Double x = Double.valueOf('NaN');
            observed = 'write';
            m.put('k', x);
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + m.size());
    }
    @IsTest static void zeroRatio() {
        Map<String,Decimal> m = new Map<String,Decimal>();
        String observed = 'input';
        try {
            Double x = 0.0 / 0;
            observed = 'write';
            m.put('k', x);
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + m.size());
    }
}
