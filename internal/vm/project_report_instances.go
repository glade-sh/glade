package vm

import (
	"crypto/rand"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Keep the request private. Apex sees a snapshot of its public fields.
// A held instance can read completed results without changing its status.
func (vm *VM) submitProjectReport(report storage.ProjectReportMetadata, metadata Value, details bool) (Value, error) {
	if !vm.newRefusals() {
		// Glade 0.5.4 refused every asynchronous report. Without a row below
		// API 50 that answer stays.
		return Null, reportsReportBoundary("reports.ReportManager.runAsyncReport", databaseResultIDValue(report.ID))
	}
	if err := vm.projectReportAccess(report); err != nil {
		return Null, err
	}
	rid := databaseResultIDValue(report.ID)
	explicit := metadata.Kind != ValueNull
	if len(report.Columns) == 0 || explicit && !reportMetadataStrictMatches(metadata, vm.projectReportMetadata(vm.projectReportForUser(report))) {
		return Null, reportsReportBoundary("reports.ReportManager.runAsyncReport", rid)
	}
	owner := vm.currentUserID()
	beforeStop := vm.testContext != nil && !vm.testContext.Stopped
	if beforeStop {
		for _, req := range vm.reportInstances {
			if req.Fields["beforeStop"].Bool && req.Fields["ownerId"].Text == owner && req.Fields["reportId"].Text == rid.Text &&
				req.Fields["explicit"].Bool == explicit && req.Fields["details"].Bool == details {
				return vm.reportInstanceSnapshot(req), nil
			}
		}
	}
	// A saved instance ID can outlive this VM's request table.
	var id string
	for {
		id = apexIDTo18("0LG" + rand.Text()[:12])
		if _, exists := vm.reportInstances[id]; !exists {
			break
		}
	}
	req := Object("reports.ReportInstance")
	req.Fields["id"] = databaseResultIDValue(storage.ID(id))
	req.Fields["reportId"] = rid
	req.Fields["ownerId"] = databaseResultIDValue(storage.ID(owner))
	req.Fields["requestDate"] = platformScalar("Datetime", formatPlatformDatetime(vm.readClock()))
	req.Fields["completionDate"] = Null
	req.Fields["beforeStop"] = Bool(beforeStop)
	req.Fields["explicit"] = Bool(explicit)
	req.Fields["details"] = Bool(details)
	req.Fields["api"] = String(vm.currentMethod.APIVersion)
	req.Fields["savedApi"] = String(vm.currentMethod.SavedAPIVersion)
	vm.reportInstances[id] = req
	return vm.reportInstanceSnapshot(req), nil
}

func (vm *VM) localReportRequest(id Value) (Value, bool) {
	key := scalarText(id)
	if len(key) == 15 {
		key = apexIDTo18(key)
	}
	req, ok := vm.reportInstances[key]
	return req, ok && req.Fields["ownerId"].Text == vm.currentUserID()
}

func (vm *VM) reportInstanceComplete(req Value) bool {
	complete := req.Fields["beforeStop"].Bool && vm.testContext != nil && vm.testContext.Stopped && !vm.testContext.StopDraining
	if complete && req.Fields["completionDate"].Kind == ValueNull {
		req.Fields["completionDate"] = platformScalar("Datetime", formatPlatformDatetime(vm.readClock()))
	}
	return complete
}

func (vm *VM) reportInstanceSnapshot(req Value) Value {
	instance := Object("reports.ReportInstance")
	status := "New"
	if vm.reportInstanceComplete(req) {
		status = "Success"
	}
	instance.Fields["status"] = String(status)
	for _, key := range []string{"id", "reportId", "ownerId", "requestDate", "completionDate"} {
		instance.Fields[key] = req.Fields[key]
	}
	return instance
}

func (vm *VM) projectReportInstances(report storage.ProjectReportMetadata) (Value, error) {
	if !vm.newRefusals() {
		return Null, reportsReportBoundary("reports.ReportManager.getReportInstances", databaseResultIDValue(report.ID))
	}
	if err := vm.projectReportAccess(report); err != nil {
		return Null, err
	}
	owner := vm.currentUserID()
	var ids []string
	for id, req := range vm.reportInstances {
		if req.Fields["reportId"].Text == string(report.ID) && req.Fields["ownerId"].Text == owner {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	items := make([]Value, 0, len(ids))
	for _, id := range ids {
		items = append(items, vm.reportInstanceSnapshot(vm.reportInstances[id]))
	}
	return typedList("List<reports.ReportInstance>", items...), nil
}

func (vm *VM) reportInstanceMember(instance Value, method string) (Value, bool, error) {
	req, ok := vm.localReportRequest(instance.Fields["id"])
	if !ok {
		return Null, false, nil
	}
	if strings.EqualFold(method, "getReportResults") {
		report, ok := vm.projectReportDefinition(req.Fields["reportId"])
		if !ok {
			return Null, true, reportsReportBoundary("reports.ReportInstance.getReportResults", req.Fields["reportId"])
		}
		// The report belongs to its submission, whoever reads the results.
		caller, context := vm.currentMethod, vm.typeContextNow
		vm.currentMethod.APIVersion, vm.currentMethod.SavedAPIVersion = req.Fields["api"].Text, req.Fields["savedApi"].Text
		vm.typeContextNow = nil
		defer func() { vm.currentMethod, vm.typeContextNow = caller, context }()
		if err := vm.projectReportAccess(report); err != nil {
			return Null, true, err
		}
		if !vm.reportInstanceComplete(req) {
			return Null, true, newExceptionError("System.NoDataFoundException", "The report results aren't available because the instance has not finished running.")
		}
		results, err := vm.runProjectReport(report, Null, req.Fields["details"].Bool)
		return results, true, err
	}
	if suffix, ok := passiveAccessorSuffix(method, "get"); ok {
		if _, v, found := objectFieldValue(instance, suffix); found {
			return v, true, nil
		}
	}
	return Null, false, nil
}
