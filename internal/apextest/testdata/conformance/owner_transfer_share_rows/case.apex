        Id incoming = [SELECT Id FROM User WHERE LastName='Transfer Probe Incoming' LIMIT 1].Id;
        Id reader = [SELECT Id FROM Group WHERE DeveloperName='CapShareGroup' LIMIT 1].Id;
        Case ticket = new Case(Subject='Probe Case', Status='New', Origin='Phone');
        insert ticket;
        insert new List<CaseShare>{
            new CaseShare(CaseId=ticket.Id, UserOrGroupId=incoming, CaseAccessLevel='Read', RowCause='Manual'),
            new CaseShare(CaseId=ticket.Id, UserOrGroupId=reader, CaseAccessLevel='Read', RowCause='Manual')
        };
        Integer before = [SELECT count() FROM CaseShare WHERE CaseId=:ticket.Id AND RowCause='Manual'];
        ticket.OwnerId=incoming;
        update ticket;
        Integer incomingAfter = [SELECT count() FROM CaseShare WHERE CaseId=:ticket.Id AND RowCause='Manual' AND UserOrGroupId=:incoming];
        Integer otherAfter = [SELECT count() FROM CaseShare WHERE CaseId=:ticket.Id AND RowCause='Manual' AND UserOrGroupId=:reader];
        System.assert(false,'CASE_TRANSFER|'+before+','+incomingAfter+','+otherAfter+'|END');
