package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// A posted FeedItem contains service-populated output objects. Direct
// construction of the same subtype leaves its corresponding fields null.
func (vm *VM) postedConnectAPIFeedItem(item storage.Record, input Value) Value {
	api := "/services/data/v" + vm.connectAPIAPIVersion()
	actor := vm.chatterUserSummary(api)
	result := Object("ConnectApi.FeedItem")
	result.Fields["id"] = databaseResultIDValue(item.ID)
	result.Fields["url"] = String("/services/data/vXX.X/connect/feed-elements/" + string(item.ID))
	result.Fields["feedElementType"] = vm.connectApiEnumValue("ConnectApi.FeedElementType", "FeedItem")
	result.Fields["body"] = connectAPIChatterOutputBody(input)
	result.Fields["actor"] = actor
	if displayIDText(recordFieldString(item, "ParentId")) == actor.Fields["id"].Text {
		result.Fields["parent"] = actor
	}
	result.Fields["createdDate"] = platformScalar("Datetime", item.System.CreatedDate)
	result.Fields["modifiedDate"] = platformScalar("Datetime", item.System.LastModifiedDate)
	result.Fields["relativeCreatedDate"] = String("Just now")
	result.Fields["isDeleteRestricted"] = Bool(false)
	result.Fields["isSharable"] = Bool(true)
	result.Fields["event"] = Bool(false)
	result.Fields["hasVerifiedComment"] = Bool(false)
	result.Fields["photoUrl"] = actor.Fields["photo"].Fields["smallPhotoUrl"]
	result.Fields["type"] = vm.connectApiEnumValue("ConnectApi.FeedItemType", recordFieldString(item, "Type"))
	result.Fields["visibility"] = vm.connectApiEnumValue("ConnectApi.FeedItemVisibilityType", "AllUsers")
	result.Fields["capabilities"] = Object("ConnectApi.FeedElementCapabilities")

	client := Object("ConnectApi.ClientInfo")
	client.Fields["applicationName"] = String("Salesforce CLI")
	client.Fields["applicationUrl"] = String("https://developer.salesforce.com/tools/sfdxcli")
	result.Fields["clientInfo"] = client

	result.Fields["header"] = Object("ConnectApi.MessageBody")
	return result
}

func (vm *VM) chatterUserSummary(api string) Value {
	userID := displayIDText(vm.currentUserID())
	first := vm.currentUserInfoField("FirstName", "System")
	last := vm.currentUserInfoField("LastName", "User")
	name := strings.TrimSpace(first + " " + last)
	user := Object("ConnectApi.UserSummary")
	user.Fields["id"] = String(userID)
	user.Fields["url"] = String(api + "/chatter/users/" + userID)
	user.Fields["type"] = String("User")
	user.Fields["userType"] = vm.connectApiEnumValue("ConnectApi.UserType", "Internal")
	user.Fields["firstName"] = String(first)
	user.Fields["lastName"] = String(last)
	user.Fields["name"] = String(name)
	user.Fields["displayName"] = String(name)
	user.Fields["communityNickname"] = String(vm.currentUserInfoField("CommunityNickname", name))
	user.Fields["companyName"] = String(vm.currentUserInfoField("CompanyName", vm.firstOrgRecordString("Organization", "Name", "Local Organization")))
	user.Fields["isActive"] = Bool(true)
	user.Fields["isInThisCommunity"] = Bool(true)

	motif := Object("ConnectApi.Motif")
	motif.Fields["color"] = String("1B96FF")
	motif.Fields["largeIconUrl"] = String("/img/icon/profile64.png")
	motif.Fields["mediumIconUrl"] = String("/img/icon/profile32.png")
	motif.Fields["smallIconUrl"] = String("/img/icon/profile16.png")
	user.Fields["motif"] = motif

	outOfOffice := Object("ConnectApi.OutOfOffice")
	outOfOffice.Fields["message"] = String("")
	user.Fields["outOfOffice"] = outOfOffice

	origin, err := vm.orgDomainURL()
	if err != nil {
		origin = vm.salesforceBaseURL()
	}
	contentHost := localDomainHostname(hostFromURLText(origin), "ContentHostname", "")
	photo := Object("ConnectApi.Photo")
	photo.Fields["largePhotoUrl"] = String("https://" + contentHost + "/profilephoto/005/F")
	photo.Fields["mediumPhotoUrl"] = String("https://" + contentHost + "/profilephoto/005/M")
	photo.Fields["smallPhotoUrl"] = String("https://" + contentHost + "/profilephoto/005/T")
	photo.Fields["fullEmailPhotoUrl"] = String(origin + "/img/userprofile/default_profile_200_v2.png?fromEmail=1")
	photo.Fields["standardEmailPhotoUrl"] = String(origin + "/img/userprofile/default_profile_45_v2.png?fromEmail=1")
	photo.Fields["url"] = String(api + "/connect/user-profiles/" + userID + "/photo")
	user.Fields["photo"] = photo
	return user
}
