        Id incoming = [SELECT Id FROM User WHERE LastName='Transfer Probe Incoming' LIMIT 1].Id;
        Id reader = [SELECT Id FROM Group WHERE DeveloperName='CapShareGroup' LIMIT 1].Id;
        Account standard = new Account(Name='Probe Account');
        TransferItem__c custom = new TransferItem__c(Name='Probe Item');
        insert standard;
        insert custom;
        insert new List<AccountShare>{
            new AccountShare(AccountId=standard.Id, UserOrGroupId=incoming, AccountAccessLevel='Read',
                OpportunityAccessLevel='None', CaseAccessLevel='None', RowCause='Manual'),
            new AccountShare(AccountId=standard.Id, UserOrGroupId=reader, AccountAccessLevel='Read',
                OpportunityAccessLevel='None', CaseAccessLevel='None', RowCause='Manual')
        };
        insert new List<TransferItem__Share>{
            new TransferItem__Share(ParentId=custom.Id, UserOrGroupId=incoming, AccessLevel='Read', RowCause='Manual'),
            new TransferItem__Share(ParentId=custom.Id, UserOrGroupId=reader, AccessLevel='Read', RowCause='Manual'),
            new TransferItem__Share(ParentId=custom.Id, UserOrGroupId=reader, AccessLevel='Read', RowCause='Audit__c')
        };
        Id oldShareId = [SELECT Id FROM TransferItem__Share WHERE ParentId=:custom.Id AND RowCause='Owner'].Id;
        Integer standardBefore = [SELECT count() FROM AccountShare WHERE AccountId=:standard.Id AND RowCause='Manual'];
        Integer customBefore = [SELECT count() FROM TransferItem__Share WHERE ParentId=:custom.Id AND RowCause='Manual'];
        standard.OwnerId=incoming;
        custom.OwnerId=incoming;
        update standard;
        update custom;
        TransferItem__Share newOwner = [SELECT Id, UserOrGroupId FROM TransferItem__Share WHERE ParentId=:custom.Id AND RowCause='Owner'];
        Integer stIncoming = [SELECT count() FROM AccountShare WHERE AccountId=:standard.Id AND RowCause='Manual' AND UserOrGroupId=:incoming];
        Integer stOther = [SELECT count() FROM AccountShare WHERE AccountId=:standard.Id AND RowCause='Manual' AND UserOrGroupId=:reader];
        Integer ctIncoming = [SELECT count() FROM TransferItem__Share WHERE ParentId=:custom.Id AND RowCause='Manual' AND UserOrGroupId=:incoming];
        Integer ctOther = [SELECT count() FROM TransferItem__Share WHERE ParentId=:custom.Id AND RowCause='Manual' AND UserOrGroupId=:reader];
        Integer audit = [SELECT count() FROM TransferItem__Share WHERE ParentId=:custom.Id AND RowCause='Audit__c' AND UserOrGroupId=:reader];
        System.assert(false,'OWNER_TRANSFER|'+standardBefore+','+customBefore+'|'+stIncoming+','+stOther+'|'+ctIncoming+','+ctOther+','+audit+'|'+(newOwner.UserOrGroupId==incoming)+','+(newOwner.Id==oldShareId)+'|END');
