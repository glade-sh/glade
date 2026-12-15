package typesys

import "strings"

// The public stubs combine members from TestHarness classes and Slack API
// DTOs under the same top-level names. Expose the documented TestHarness
// members on their nested classes without adding unrelated DTO methods.
// https://developer.salesforce.com/docs/platform/salesforce-slack-sdk/guide/apex_ref_testharness.html
func slackTestHarnessSymbolOverlays() []StandardSymbolSpec {
	methodsByType := map[string]string{
		"Actions":        "getComponent getComponentByName getComponentCount getName",
		"Button":         "click getConfirm getLabel getName getStyle getUrl getValue",
		"Channel":        "addUser canBeOpenedByUser getId getLocale getMessageCount getMessages getName getTeam isPrivate removeUser sendMessage",
		"Confirm":        "getConfirm getDeny getStyle getText getTitle",
		"Datasource":     "getDefinition getProperties",
		"DatePicker":     "getConfirm getInitialValue getName getPlaceholder getValue setValue",
		"Enterprise":     "getId getName",
		"ExternalSelect": "getConfirm getDatasource getInitialMultiselectValue getInitialOptions getInitialValue getMaxSelection getMinQueryLength getMultiselectValue getName getOptionGroups getOptions getPlaceholder getValue isMultiselect query setMultiselectValue setValue",
		"Filter":         "getExcludeBotUsers getExcludeExternalShared getInclude",
		"Header":         "getName getText",
		"Home":           "getButtonByLabel getComponent getComponentByName getComponentCount getInputByLabel",
		"Input":          "getComponent getComponentByName getHint getLabel getName isRequired",
		"Message":        "canBeSeenByUser getButtonByLabel getChannel getComponent getComponentByName getComponentCount getInputByLabel getMessageTs getText isEphemeralMessage",
		"Modal":          "close getButtonByLabel getCloseLabel getComponent getComponentByName getComponentCount getInputByLabel getInputError getInputErrorBlocks getSubmitLabel getTitle hasInputErrors submit",
		"Option":         "getDescription getIdentifier getLabel getUrl getValue",
		"OptionGroup":    "getLabel getOptions",
		"Section":        "getComponent getComponentByName getFieldCount getFieldText getName getText",
		"SelectInput":    "getConfirm getInitialMultiselectValue getInitialValue getMaxSelection getMultiselectValue getName getOptions getOptionsGroups getPlaceholder getValue isMultiselect setMultiselectValue setValue",
		"State":          "clearAllClientMocks clearAppClientMock clearBotClientMock clearUserClientMock createDirectChannel createEnterprise createPrivateChannel createPublicChannel createTeam createUser createUserSession getChannel getChannels getDefaultChannel getDefaultEnterprise getDefaultTeam getDefaultUser getLocale getUser getUserByUsername getUsers setAppClientMock setBotClientMock setLocale setUserClientMock",
		"Team":           "getChannels getEnterprise getId getTeamDomain",
		"TextInput":      "getInitialValue getMaxLength getMinLength getName getPlaceholder getValue isMultiline setValue",
		"User":           "getId getLocale getName getTeam getUsername",
		"UserSession":    "closeAllModals closeModal executeEvent executeGlobalShortcut executeMessageShortcut executeSlashCommand getAppHome getMessageCount getMessages getModalStack getOpenChannel getState getTopModal getUser openAppHome openChannel postMessage",
	}
	overlays := make([]StandardSymbolSpec, 0, len(methodsByType))
	for _, spec := range systemStubSymbolSpecs {
		name, slack := strings.CutPrefix(spec.Name, "Slack.")
		members, harness := methodsByType[name]
		if !slack || !harness {
			continue
		}
		members = " " + members + " "
		overlay := StandardSymbolSpec{Name: "Slack.TestHarness." + name}
		for _, method := range spec.Methods {
			if strings.Contains(members, " "+method.Name+" ") && slackTestHarnessMethod(name, method) {
				overlay.Methods = append(overlay.Methods, method)
			}
		}
		overlays = append(overlays, overlay)
	}
	return overlays
}

func slackTestHarnessMethod(class string, method StandardMethodSpec) bool {
	switch class + "." + method.Name {
	case "Message.getChannel":
		return method.ReturnType == "Slack.TestHarness.Channel"
	case "Option.getValue":
		return method.ReturnType == "Boolean"
	case "OptionGroup.getOptions":
		return method.ReturnType == "List<Slack.TestHarness.Option>"
	case "State.createPublicChannel", "State.createUser":
		// The flattened shape also carries undocumented overloads.
		for _, param := range method.ParameterSpecs {
			if param.Name == "locale" {
				return false
			}
		}
	}
	return true
}
