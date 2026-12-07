package storage

import "slices"

// The Developer REST describes at API 62.0 and 67.0 agree on this list.
var messagingMessageTypePicklistValues = []PicklistValue{
	{Value: "Text", Label: "Text", Active: true},
	{Value: "Facebook", Label: "Facebook", Active: true},
	{Value: "Line", Label: "Line", Active: true},
	{Value: "GoogleHome", Label: "Google Home", Active: true},
	{Value: "Alexa", Label: "Alexa", Active: true},
	{Value: "Omega", Label: "Omega", Active: true},
	{Value: "AppleBusinessChat", Label: "Apple Messages for Business", Active: true},
	{Value: "WeChat", Label: "WeChat", Active: true},
	{Value: "WebChat", Label: "Chat", Active: true},
	{Value: "WhatsApp", Label: "WhatsApp", Active: true},
	{Value: "Phone", Label: "Phone", Active: true},
	{Value: "EmbeddedMessaging", Label: "Embedded Messaging", Active: true},
	{Value: "Voice", Label: "Voice", Active: true},
	{Value: "Custom", Label: "Custom", Active: true},
	{Value: "InternalCopilot", Label: "Internal Copilot", Active: true},
	{Value: "VoiceIntegrationPilot", Label: "Voice Integration Pilot", Active: true},
	{Value: "PstnVoice", Label: "Pstn Voice", Active: true},
	{Value: "WhatsAppVoice", Label: "WhatsApp Voice", Active: true},
	{Value: "SipVoice", Label: "Sip Voice", Active: true},
	{Value: "Email", Label: "Email", Active: true},
	{Value: "Rcs", Label: "Rcs", Active: true},
	{Value: "MsCopilot", Label: "MsCopilot", Active: true},
	{Value: "GoogleChat", Label: "Google Chat", Active: true},
	{Value: "Slack", Label: "Slack", Active: true},
	{Value: "ExternalVoice", Label: "External Voice", Active: true},
}

// StandardDescribePicklistValues returns the public describe values for a field.
// Messaging MessageType uses the complete Developer REST observations.
func StandardDescribePicklistValues(objectName string, field Field) []PicklistValue {
	if field.APIName == "MessageType" && field.RestrictedPicklistFromCatalog && !field.PicklistValuesConfigured {
		switch objectName {
		case "MessagingChannel", "MessagingEndUser":
			return slices.Clone(messagingMessageTypePicklistValues)
		}
	}
	return field.PicklistValues
}
