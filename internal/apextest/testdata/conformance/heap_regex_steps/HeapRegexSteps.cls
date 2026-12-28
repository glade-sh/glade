@IsTest
private class HeapRegexSteps {
    @IsTest static void emptyCaseXXXXXXXX() {

        Integer before = Limits.getHeapSize();

        Integer h1 = Limits.getHeapSize();

        Integer h2 = Limits.getHeapSize();

        Integer h3 = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);
    }

    @IsTest static void plainCompileXXXXX() {

        Integer before = Limits.getHeapSize();
        Pattern p = Pattern.compile('a+');
        Integer h1 = Limits.getHeapSize();
        p = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);




    }

    @IsTest static void plainShortMatcher() {

        Integer before = Limits.getHeapSize();
        Pattern p = Pattern.compile('a+');
        Integer h1 = Limits.getHeapSize();
        Matcher m = p.matcher('aaa');
        Integer h2 = Limits.getHeapSize();
        m = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);


    }

    @IsTest static void plainShortMatches() {

        Integer before = Limits.getHeapSize();
        Pattern p = Pattern.compile('a+');
        Integer h1 = Limits.getHeapSize();
        Matcher m = p.matcher('aaa');
        Integer h2 = Limits.getHeapSize();
        Boolean b = m.matches();
        Integer h3 = Limits.getHeapSize();
        b = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);
    }

    @IsTest static void plainLongMatcherX() {

        Integer before = Limits.getHeapSize();
        Pattern p = Pattern.compile('a+');
        Integer h1 = Limits.getHeapSize();
        Matcher m = p.matcher('a'.repeat(50));
        Integer h2 = Limits.getHeapSize();
        m = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);


    }

    @IsTest static void plainLongMatchesX() {

        Integer before = Limits.getHeapSize();
        Pattern p = Pattern.compile('a+');
        Integer h1 = Limits.getHeapSize();
        Matcher m = p.matcher('a'.repeat(50));
        Integer h2 = Limits.getHeapSize();
        Boolean b = m.matches();
        Integer h3 = Limits.getHeapSize();
        b = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);
    }

    @IsTest static void rangeCompileXXXXX() {

        Integer before = Limits.getHeapSize();
        Pattern p = Pattern.compile('[a-z]{2,}x');
        Integer h1 = Limits.getHeapSize();
        p = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);




    }

    @IsTest static void rangeShortMatcher() {

        Integer before = Limits.getHeapSize();
        Pattern p = Pattern.compile('[a-z]{2,}x');
        Integer h1 = Limits.getHeapSize();
        Matcher m = p.matcher('aaa');
        Integer h2 = Limits.getHeapSize();
        m = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);


    }

    @IsTest static void rangeShortMatches() {

        Integer before = Limits.getHeapSize();
        Pattern p = Pattern.compile('[a-z]{2,}x');
        Integer h1 = Limits.getHeapSize();
        Matcher m = p.matcher('aaa');
        Integer h2 = Limits.getHeapSize();
        Boolean b = m.matches();
        Integer h3 = Limits.getHeapSize();
        b = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);
    }

    @IsTest static void rangeLongMatcherX() {

        Integer before = Limits.getHeapSize();
        Pattern p = Pattern.compile('[a-z]{2,}x');
        Integer h1 = Limits.getHeapSize();
        Matcher m = p.matcher('a'.repeat(50));
        Integer h2 = Limits.getHeapSize();
        m = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);


    }

    @IsTest static void rangeLongMatchesX() {

        Integer before = Limits.getHeapSize();
        Pattern p = Pattern.compile('[a-z]{2,}x');
        Integer h1 = Limits.getHeapSize();
        Matcher m = p.matcher('a'.repeat(50));
        Integer h2 = Limits.getHeapSize();
        Boolean b = m.matches();
        Integer h3 = Limits.getHeapSize();
        b = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);
    }

    @IsTest static void passCheckXXXXXXXX() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);








    }
}
