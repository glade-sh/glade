@IsTest
private class L2OrTest {
    @IsTest static void stdAccount() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.plain('Account', 5); } }
    @IsTest static void stdContact() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.plain('Contact', 5); } }
    @IsTest static void stdOpportunity() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.plain('Opportunity', 5); } }
    @IsTest static void stdCase() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.plain('Case', 5); } }
    @IsTest static void stdLead() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.plain('Lead', 5); } }
    @IsTest static void stdTask() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.plain('Task', 5); } }
    @IsTest static void stdEvent() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.plain('Event', 5); } }
    @IsTest static void custom() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.plain('L2OrP__c', 5); } }
    @IsTest static void custom205() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.plain('L2OrP__c', 205); } }
    @IsTest static void account205() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.plain('Account', 205); } }
    @IsTest static void refuse_before() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.refuse('e'); } }
    @IsTest static void refuse_after() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.refuse('a'); } }
    @IsTest static void refuse_rule() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.refuse('v'); } }
    @IsTest static void refuse_text() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.refuse('l'); } }
    @IsTest static void refuse_thrown() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.refuse('t'); } }
    @IsTest static void odd() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.odd(); } }
    @IsTest static void types() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.types(); } }
    @IsTest static void forms() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.forms(); } }
    @IsTest static void cascadeC() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.cascade('C', new List<Integer>{2, 0, 1}); } }
    @IsTest static void cascadeCK() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.cascade('CK', new List<Integer>{2, 0, 1}); } }
    @IsTest static void cascadeKC() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.cascade('KC', new List<Integer>{2, 0, 1}); } }
    @IsTest static void cascadeOne() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.cascade('KC', new List<Integer>{1}); } }
    @IsTest static void many() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.many(205); } }
    @IsTest static void typed_Account() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.plain('Account', 5); } }
    @IsTest static void typed_Contact() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.plain('Contact', 5); } }
    @IsTest static void typed_custom() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.plain('L2OrP__c', 5); } }
    @IsTest static void typed_custom205() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.plain('L2OrP__c', 205); } }
    @IsTest static void typed_account205() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.plain('Account', 205); } }
    @IsTest static void typed_refuse_before() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.refuse('e'); } }
    @IsTest static void typed_refuse_after() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.refuse('a'); } }
    @IsTest static void typed_refuse_rule() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.refuse('v'); } }
    @IsTest static void typed_refuse_text() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.refuse('l'); } }
    @IsTest static void typed_refuse_thrown() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.refuse('t'); } }
    @IsTest static void typed_odd() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.odd(); } }
    @IsTest static void typed_cascadeC() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.cascade('C', new List<Integer>{2, 0, 1}); } }
    @IsTest static void typed_cascadeCK() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.cascade('CK', new List<Integer>{2, 0, 1}); } }
    @IsTest static void typed_cascadeKC() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.cascade('KC', new List<Integer>{2, 0, 1}); } }
    @IsTest static void typed_cascadeOne() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.cascade('KC', new List<Integer>{1}); } }
    @IsTest static void typed_many() { L2Or.grant(); System.runAs(new User(Id = UserInfo.getUserId())) { L2Or.typed = true; L2Or.many(205); } }
}
