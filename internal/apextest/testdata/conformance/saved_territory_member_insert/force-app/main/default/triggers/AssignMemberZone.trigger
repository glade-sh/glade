trigger AssignMemberZone on ServiceTerritoryMember (before insert) {
    for (ServiceTerritoryMember member : Trigger.new) {
        if (member.ServiceTerritoryId == null) {
            member.ServiceTerritoryId = [SELECT Id FROM ServiceTerritory WHERE Name = 'Harbor' LIMIT 1].Id;
        }
    }
}
