package vm

import (
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// userLocaleDescribeMinimumAPI lists the catalog entries absent from the API
// 50 view. Saved-class captures at each API through 62 give the first visible
// version; the existing API 63+ view contains all remaining catalog entries.
var userLocaleDescribeMinimumAPI = map[string]int{
	"am_ET": 51,
	"zh_MY": 52, "ht_HT": 52, "ht_US": 52, "haw_US": 52, "ru_AM": 52, "ru_BY": 52, "ru_KG": 52,
	"ru_LT": 52, "ru_MD": 52, "ru_PL": 52, "ru_UA": 52, "sm_WS": 52, "sm_US": 52,
	"en_BE": 53, "en_CY": 53, "en_DE": 53, "en_IL": 53, "en_MT": 53, "en_NL": 53, "en_AE": 53,
	"fr_MA": 53, "el_CY": 53, "kl_GL": 53,
	"ji_US":  54,
	"hmn_US": 55, "pa_IN": 55,
	"en_IT": 60,
	"en_CZ": 62, "en_DK": 62, "en_FR": 62, "en_HU": 62, "en_NO": 62, "en_PL": 62, "en_RO": 62,
	"en_SK": 62, "en_ES": 62, "en_SE": 62, "en_CH": 62,
	"en_AL": 63, "en_AD": 63, "en_AT": 63, "en_BA": 63, "en_BG": 63, "en_HR": 63, "en_DM": 63,
	"en_EE": 63, "en_FI": 63, "en_GR": 63, "en_GD": 63, "en_IS": 63, "en_JP": 63, "en_LV": 63,
	"en_LI": 63, "en_LT": 63, "en_LU": 63, "en_MC": 63, "en_ME": 63, "en_MK": 63, "en_PT": 63,
	"en_RS": 63, "en_SI": 63, "en_KR": 63, "en_KN": 63, "en_LC": 63, "en_VC": 63, "en_TW": 63,
	"en_TH": 63, "en_TR": 63, "de_LI": 63, "es_AD": 63, "sv_FI": 63,
}

func (vm *VM) beginUserLocaleDescribeTransaction() func() {
	pinned, api := vm.userLocaleDescribePinned, vm.userLocaleDescribePinnedAPI
	vm.userLocaleDescribePinned = false
	return func() {
		vm.userLocaleDescribePinned, vm.userLocaleDescribePinnedAPI = pinned, api
	}
}

// userLocaleDescribeAPI returns the source API whose locale view the current
// transaction describes. Native retains the first described view for the rest
// of the transaction (locale_sid_key/cross-version/org.tsv, warm rows).
func (vm *VM) userLocaleDescribeAPI() int {
	if vm.userLocaleDescribePinned {
		return vm.userLocaleDescribePinnedAPI
	}
	major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
	if !known || major < 50 || (major > 62 && major != 68) {
		return 0
	}
	return major
}

// userLocaleDescribeValues projects the captured source-version view without
// modifying the catalog used to validate DML. The caller caches the result.
func (vm *VM) userLocaleDescribeValues(objectName string, field storage.Field) []storage.PicklistValue {
	original := field.PicklistValues
	if objectName != "User" || field.APIName != "LocaleSidKey" || !field.RestrictedPicklistFromCatalog || field.PicklistValuesConfigured {
		return original
	}
	major := vm.userLocaleDescribeAPI()
	if major == 0 {
		return original
	}
	catalog, ok := storage.StandardObjectDefinition("User")
	if !ok {
		return original
	}
	canonical := catalog.Fields["LocaleSidKey"].PicklistValues
	if len(original) != len(canonical) || len(canonical) != 279 {
		return original
	}
	for i := range canonical {
		if original[i] != canonical[i] {
			return original
		}
	}
	insert := map[string]storage.PicklistValue{
		"en_BG": {Value: "en_BR", Label: "English (Brazil)", Active: true},
		"en_MC": {Value: "en_MX", Label: "English (Mexico)", Active: true},
		"en_RS": {Value: "en_SA", Label: "English (Saudi Arabia)", Active: true},
	}
	out := make([]storage.PicklistValue, 0, len(original)+3)
	for _, value := range original {
		if minimum := userLocaleDescribeMinimumAPI[value.Value]; major < minimum {
			continue
		}
		if major <= 57 && value.Value == "sh_ME" {
			out = append(out, storage.PicklistValue{Value: "sh_ME_USD", Label: "Montenegrin (Montenegro, USD)", Active: true})
		}
		if major == 68 {
			if extra, ok := insert[value.Value]; ok {
				out = append(out, extra)
			}
		}
		out = append(out, value)
	}
	return out
}
