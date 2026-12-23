@IsTest private class ITP_forname_two_arg {
    @IsTest static void run() {
        System.assertEquals(null, Type.forName('itpAbsentNs', 'ITPOuter.Pn'));
    }
}
