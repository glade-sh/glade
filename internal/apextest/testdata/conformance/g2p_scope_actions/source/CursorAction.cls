public with sharing class G2PCase { @AuraEnabled public static Database.PaginationCursor observe() { return Database.getPaginationCursor('SELECT Id FROM Account ORDER BY Id LIMIT 2'); } }
