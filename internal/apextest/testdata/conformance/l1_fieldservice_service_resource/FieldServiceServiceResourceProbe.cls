@IsTest
private class FieldServiceServiceResourceProbe {

    @IsTest static void technicianCannotHaveCrew() {
        ServiceCrew crew = new ServiceCrew(Name='Crew', CrewSize=1);
        insert crew;
        observe(Database.insert(new ServiceResource(Name='Technician', ResourceType='T',
            ServiceCrewId=crew.Id, RelatedRecordId=UserInfo.getUserId()), false));
    }

    @IsTest static void missingRelatedRecord() {
        observe(Database.insert(new ServiceResource(Name='Resource', ResourceType='T', RelatedRecordId=null), false));
    }

    @IsTest static void nonMobileLocation() {
        SObject site = Schema.getGlobalDescribe().get('Location').newSObject();
        site.put('Name', 'Inventory site');
        site.put('IsInventoryLocation', true);
        site.put('IsMobile', false);
        insert site;
        observe(Database.insert(new ServiceResource(Name='Resource', ResourceType='T',
            RelatedRecordId=UserInfo.getUserId(), LocationId=(Id)site.get('Id')), false));
    }

    @IsTest static void mobileInventoryLocation() {
        SObject site = Schema.getGlobalDescribe().get('Location').newSObject();
        site.put('Name', 'Inventory site');
        site.put('IsInventoryLocation', true);
        site.put('IsMobile', true);
        insert site;
        insert new ServiceResource(Name='Resource', ResourceType='T',
            RelatedRecordId=UserInfo.getUserId(), LocationId=(Id)site.get('Id'));
    }

    @IsTest static void crewDoesNotRequireRelatedUser() {
        ServiceCrew crew = new ServiceCrew(Name='Crew', CrewSize=1);
        insert crew;
        insert new ServiceResource(Name='Crew resource', ResourceType='C', IsActive=false,
            ServiceCrewId=crew.Id, RelatedRecordId=null);
    }

    @IsTest static void activeCrewRequiresActiveMember() {
        observe(insertActiveCrewResource(null, 0, 0));
    }

    @IsTest static void activeCrewAllowsCurrentMember() {
        System.assert(insertActiveCrewResource(true, -1, 1).isSuccess());
    }

    @IsTest static void activeCrewWithInactiveTechnician() {
        observe(insertActiveCrewResource(false, -1, 1));
    }

    @IsTest static void activeCrewWithFutureMember() {
        System.assert(insertActiveCrewResource(true, 1, 2).isSuccess());
    }

    @IsTest static void activeCrewWithExpiredMember() {
        System.assert(insertActiveCrewResource(true, -2, -1).isSuccess());
    }

    private static Database.SaveResult insertActiveCrewResource(Boolean technicianActive, Integer startDays, Integer endDays) {
        ServiceCrew crew = new ServiceCrew(Name='Crew', CrewSize=1);
        insert crew;
        if (technicianActive != null) {
            ServiceResource technician = new ServiceResource(Name='Crew technician', ResourceType='T',
                IsActive=technicianActive, RelatedRecordId=UserInfo.getUserId());
            insert technician;
            Datetime now = System.now();
            insert new ServiceCrewMember(ServiceCrewId=crew.Id, ServiceResourceId=technician.Id,
                StartDate=now.addDays(startDays), EndDate=now.addDays(endDays));
        }
        return Database.insert(new ServiceResource(Name='Crew resource', ResourceType='C',
            IsActive=true, ServiceCrewId=crew.Id, RelatedRecordId=null), false);
    }

    @IsTest static void assignmentRequiresAppointment() {
        ServiceResource resource = new ServiceResource(Name='Resource', ResourceType='T',
            RelatedRecordId=UserInfo.getUserId(), IsActive=true);
        insert resource;
        observe(Database.insert(new AssignedResource(ServiceResourceId=resource.Id), false));
    }

    private static void observe(Database.SaveResult result) {
        if (result.isSuccess()) return;
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        }));
    }
}
