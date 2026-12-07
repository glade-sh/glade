@IsTest private class CaseTeamRoleProbe {
    @IsTest static void missingRole() {
        CaseTeamTemplate team = new CaseTeamTemplate(Name = 'Case team');
        insert team;
        Database.SaveResult result = Database.insert(new CaseTeamTemplateMember(TeamTemplateId = team.Id, MemberId = UserInfo.getUserId()), false);
        CaseTeamRole role = new CaseTeamRole(Name = 'Case team viewer', AccessLevel = 'Read', PreferencesVisibleInCSP = false);
        insert role;
        insert new CaseTeamTemplateMember(TeamTemplateId = team.Id, MemberId = UserInfo.getUserId(), TeamRoleId = role.Id);
        observe(result, true);
    }

    @IsTest static void clearedRole() {
        CaseTeamTemplate team = new CaseTeamTemplate(Name = 'Case team');
        insert team;
        CaseTeamRole role = new CaseTeamRole(Name = 'Case team viewer', AccessLevel = 'Read', PreferencesVisibleInCSP = false);
        insert role;
        CaseTeamTemplateMember membership = new CaseTeamTemplateMember(TeamTemplateId = team.Id, MemberId = UserInfo.getUserId(), TeamRoleId = role.Id);
        insert membership;
        observe(Database.update(new CaseTeamTemplateMember(Id = membership.Id, TeamRoleId = null), false), false);
    }

    private static void observe(Database.SaveResult result, Boolean captureFields) {
        Map<String, Object> observation = new Map<String, Object>();
        if (!result.isSuccess()) {
            Database.Error err = result.getErrors()[0];
            observation.put('statusCode', String.valueOf(err.getStatusCode()));
            observation.put('message', err.getMessage());
            if (captureFields) {
                observation.put('fields', err.getFields());
            }
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(observation));
    }
}
