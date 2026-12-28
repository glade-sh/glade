@IsTest private class DoubleToDecimalCopy {
    @IsTest static void finite() {
        List<Decimal> d = new List<Decimal>{7};
        String observed = 'input';
        try {
            Double x = Double.valueOf('2.5');
            observed = 'write';
            d = new List<Decimal>(new List<Double>{x});
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + d.size() + '|' + d[0]);
    }
    @IsTest static void largeValue() {
        List<Decimal> d = new List<Decimal>{7};
        String observed = 'input';
        try {
            Double x = Double.valueOf('1e400');
            observed = 'write';
            d = new List<Decimal>(new List<Double>{x});
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + d.size() + '|' + d[0]);
    }
    @IsTest static void infiniteValue() {
        List<Decimal> d = new List<Decimal>{7};
        String observed = 'input';
        try {
            Double x = Double.valueOf('Infinity');
            observed = 'write';
            d = new List<Decimal>(new List<Double>{x});
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + d.size() + '|' + d[0]);
    }
    @IsTest static void nanValue() {
        List<Decimal> d = new List<Decimal>{7};
        String observed = 'input';
        try {
            Double x = Double.valueOf('NaN');
            observed = 'write';
            d = new List<Decimal>(new List<Double>{x});
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + d.size() + '|' + d[0]);
    }
    @IsTest static void zeroRatio() {
        List<Decimal> d = new List<Decimal>{7};
        String observed = 'input';
        try {
            Double x = 0.0 / 0;
            observed = 'write';
            d = new List<Decimal>(new List<Double>{x});
            observed = 'ok';
        } catch (Exception e) {
            observed += ' ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, observed + '|' + d.size() + '|' + d[0]);
    }
}
