@IsTest private class G2CChecks {
    @IsTest static void tnestedOne() {
        System.assertEquals(1, new G2CReaders.InnerOne().read('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'nestedOne one');
        System.assertEquals(0, new G2CReaders.InnerOne().read('SELECT Id FROM User WHERE Id = null'), 'nestedOne empty');
    }

    @IsTest static void tnestedTwo() {
        System.assertEquals(1, new G2CReaders.InnerTwo().read('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'nestedTwo one');
        System.assertEquals(0, new G2CReaders.InnerTwo().read('SELECT Id FROM User WHERE Id = null'), 'nestedTwo empty');
    }

    @IsTest static void tone() {
        System.assertEquals(1, G2CReaders.one('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'one one');
        System.assertEquals(0, G2CReaders.one('SELECT Id FROM User WHERE Id = null'), 'one empty');
    }

    @IsTest static void ttwo() {
        System.assertEquals(1, G2CReaders.two('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'two one');
        System.assertEquals(0, G2CReaders.two('SELECT Id FROM User WHERE Id = null'), 'two empty');
    }

    @IsTest static void tboundRead() {
        System.assertEquals(1, G2CReaders.boundRead(UserInfo.getUserId()), 'boundRead one');
        System.assertEquals(0, G2CReaders.boundRead(null), 'boundRead empty');
    }

    @IsTest static void tqualifiedOne() {
        System.assertEquals(1, G2CReaders.qualifiedOne('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'qualifiedOne one');
        System.assertEquals(0, G2CReaders.qualifiedOne('SELECT Id FROM User WHERE Id = null'), 'qualifiedOne empty');
    }

    @IsTest static void tqualifiedTwo() {
        System.assertEquals(1, G2CReaders.qualifiedTwo('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'qualifiedTwo one');
        System.assertEquals(0, G2CReaders.qualifiedTwo('SELECT Id FROM User WHERE Id = null'), 'qualifiedTwo empty');
    }

    @IsTest static void tlocalRead() {
        System.assertEquals(1, G2CReaders.localRead('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'localRead one');
        System.assertEquals(0, G2CReaders.localRead('SELECT Id FROM User WHERE Id = null'), 'localRead empty');
    }

    @IsTest static void tfieldRead() {
        System.assertEquals(1, G2CReaders.fieldRead('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'fieldRead one');
        System.assertEquals(0, G2CReaders.fieldRead('SELECT Id FROM User WHERE Id = null'), 'fieldRead empty');
    }

    @IsTest static void tparameterRead() {
        System.assertEquals(1, G2CReaders.parameterRead('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'parameterRead one');
        System.assertEquals(0, G2CReaders.parameterRead('SELECT Id FROM User WHERE Id = null'), 'parameterRead empty');
    }

    @IsTest static void treturnedRead() {
        System.assertEquals(1, G2CReaders.returnedRead('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'returnedRead one');
        System.assertEquals(0, G2CReaders.returnedRead('SELECT Id FROM User WHERE Id = null'), 'returnedRead empty');
    }

    @IsTest static void tregularUserParameter() {
        System.assertEquals(1, G2CReaders.regularUserParameter('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\'', System.AccessLevel.USER_MODE), 'regularUserParameter one');
        System.assertEquals(0, G2CReaders.regularUserParameter('SELECT Id FROM User WHERE Id = null', System.AccessLevel.USER_MODE), 'regularUserParameter empty');
    }

    @IsTest static void tregularUserLocal() {
        System.assertEquals(1, G2CReaders.regularUserLocal('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'regularUserLocal one');
        System.assertEquals(0, G2CReaders.regularUserLocal('SELECT Id FROM User WHERE Id = null'), 'regularUserLocal empty');
    }

    @IsTest static void tregularUserConstant() {
        System.assertEquals(1, G2CReaders.regularUserConstant('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'regularUserConstant one');
        System.assertEquals(0, G2CReaders.regularUserConstant('SELECT Id FROM User WHERE Id = null'), 'regularUserConstant empty');
    }

    @IsTest static void tqualifiedUserParameter() {
        System.assertEquals(1, G2CReaders.qualifiedUserParameter('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\'', System.AccessLevel.USER_MODE), 'qualifiedUserParameter one');
        System.assertEquals(0, G2CReaders.qualifiedUserParameter('SELECT Id FROM User WHERE Id = null', System.AccessLevel.USER_MODE), 'qualifiedUserParameter empty');
    }

    @IsTest static void tqualifiedUserLocal() {
        System.assertEquals(1, G2CReaders.qualifiedUserLocal('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'qualifiedUserLocal one');
        System.assertEquals(0, G2CReaders.qualifiedUserLocal('SELECT Id FROM User WHERE Id = null'), 'qualifiedUserLocal empty');
    }

    @IsTest static void tqualifiedUserConstant() {
        System.assertEquals(1, G2CReaders.qualifiedUserConstant('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'qualifiedUserConstant one');
        System.assertEquals(0, G2CReaders.qualifiedUserConstant('SELECT Id FROM User WHERE Id = null'), 'qualifiedUserConstant empty');
    }

    @IsTest static void tregularSystemParameter() {
        System.assertEquals(1, G2CReaders.regularSystemParameter('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\'', System.AccessLevel.SYSTEM_MODE), 'regularSystemParameter one');
        System.assertEquals(0, G2CReaders.regularSystemParameter('SELECT Id FROM User WHERE Id = null', System.AccessLevel.SYSTEM_MODE), 'regularSystemParameter empty');
    }

    @IsTest static void tregularSystemLocal() {
        System.assertEquals(1, G2CReaders.regularSystemLocal('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'regularSystemLocal one');
        System.assertEquals(0, G2CReaders.regularSystemLocal('SELECT Id FROM User WHERE Id = null'), 'regularSystemLocal empty');
    }

    @IsTest static void tregularSystemConstant() {
        System.assertEquals(1, G2CReaders.regularSystemConstant('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'regularSystemConstant one');
        System.assertEquals(0, G2CReaders.regularSystemConstant('SELECT Id FROM User WHERE Id = null'), 'regularSystemConstant empty');
    }

    @IsTest static void tqualifiedSystemParameter() {
        System.assertEquals(1, G2CReaders.qualifiedSystemParameter('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\'', System.AccessLevel.SYSTEM_MODE), 'qualifiedSystemParameter one');
        System.assertEquals(0, G2CReaders.qualifiedSystemParameter('SELECT Id FROM User WHERE Id = null', System.AccessLevel.SYSTEM_MODE), 'qualifiedSystemParameter empty');
    }

    @IsTest static void tqualifiedSystemLocal() {
        System.assertEquals(1, G2CReaders.qualifiedSystemLocal('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'qualifiedSystemLocal one');
        System.assertEquals(0, G2CReaders.qualifiedSystemLocal('SELECT Id FROM User WHERE Id = null'), 'qualifiedSystemLocal empty');
    }

    @IsTest static void tqualifiedSystemConstant() {
        System.assertEquals(1, G2CReaders.qualifiedSystemConstant('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'qualifiedSystemConstant one');
        System.assertEquals(0, G2CReaders.qualifiedSystemConstant('SELECT Id FROM User WHERE Id = null'), 'qualifiedSystemConstant empty');
    }
}
