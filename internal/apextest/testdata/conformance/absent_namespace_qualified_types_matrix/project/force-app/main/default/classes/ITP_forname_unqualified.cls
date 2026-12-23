@IsTest private class ITP_forname_unqualified {
    @IsTest static void run() {
        System.assertEquals('ITPOuter.Pn', Type.forName('ITPOuter.Pn').getName());
    }
}
