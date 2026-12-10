public with sharing class CommittedContactSeed {
    public static void insertSharedRecords(Id recipient) {
        Account sharedParent = new Account(Name='Shared parent');
        Account hiddenParent = new Account(Name='Private parent');
        insert new List<Account>{sharedParent, hiddenParent};
        insert new List<Contact>{
            new Contact(AccountId=sharedParent.Id, LastName='Probe Match'),
            new Contact(AccountId=sharedParent.Id, LastName='Sibling'),
            new Contact(AccountId=hiddenParent.Id, LastName='Probe Match')
        };
        insert new AccountShare(AccountId=sharedParent.Id, UserOrGroupId=recipient,
            AccountAccessLevel='Read', OpportunityAccessLevel='None',
            CaseAccessLevel='None', RowCause='Manual');
        System.debug('BIND|sharedParent|' + sharedParent.Id);
        System.debug('BIND|hiddenParent|' + hiddenParent.Id);
    }
}
