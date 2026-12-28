@IsTest
private class HeapCryptoLong {
    @IsTest static void emptyCaseX() {

        Integer before = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);
    }

    @IsTest static void randomLong() {

        Integer before = Limits.getHeapSize();
        Crypto.getRandomLong();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);
    }

    @IsTest static void randomIntX() {

        Integer before = Limits.getHeapSize();
        Crypto.getRandomInteger();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);
    }

    @IsTest static void parseLongX() {

        Integer before = Limits.getHeapSize();
        Long.valueOf('5');
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);
    }

    @IsTest static void passCheckX() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);


    }
}
