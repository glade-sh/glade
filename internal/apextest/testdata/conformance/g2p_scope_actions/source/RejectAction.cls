public with sharing class G2PCase {
    @AuraEnabled public static Database.PaginationCursor observe() {
        return new Account();
    }
}
