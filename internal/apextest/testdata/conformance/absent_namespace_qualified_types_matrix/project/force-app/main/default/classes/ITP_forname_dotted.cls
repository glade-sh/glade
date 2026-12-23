@IsTest private class ITP_forname_dotted {
    @IsTest static void run() {
        System.assertEquals(null, Type.forName('itpAbsentNs.ITPOuter.Pn'));
    }
}
