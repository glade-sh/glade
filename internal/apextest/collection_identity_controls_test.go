package apextest

import (
	"slices"
	"testing"
)

// Local controls at an adjacent API keep the successful cases separate.
// NATIVE collection_member_identity/org.tsv:2-17,18-29,30-45,62-73 istest and anonymous 50,62,67,68
func TestCollectionIdentityControls(t *testing.T) {
	root := writeApexProject(t, "63.0", map[string]string{
		"IdentityRelay": `public with sharing class IdentityRelay {
            public Boolean equals(Object other) { return true; }
            public static void append(List<Object> target, List<Object> items) {
                target.addAll(items);
            }
        }`,
		"IdentityControls": `@IsTest private class IdentityControls {
            @IsTest static void numbers() {
                List<Long> nums = new List<Long>();
                IdentityRelay.append(nums, new List<Object>{1L,2L});
                System.assertEquals(new List<Long>{1L,2L}, nums);
                IdentityRelay.append(nums, new List<Object>());
                System.assertEquals(2, nums.size());
            }
            @IsTest static void leftNull() {
                List<IdentityRelay> emptySlot = new List<IdentityRelay>{null};
                System.assert(emptySlot != new List<IdentityRelay>{new IdentityRelay()});
                System.assert(emptySlot == new List<IdentityRelay>{null});
                System.assert(null != new IdentityRelay());
            }
            @IsTest static void spellings() {
                System.runAs(new User(Id=UserInfo.getUserId())) {
                    String full = String.valueOf(UserInfo.getUserId());
                    String text = full.substring(0,15);
                    Id k = text;
                    System.assert(k == text && k == full);
                    System.assertEquals(2, new Set<String>{text,full}.size());
                    System.assertEquals(1, new Set<Id>{k,(Id)full}.size());
                    Map<Object,Integer> m = new Map<Object,Integer>{text=>1,full=>2};
                    System.assertEquals(1,m.remove(text));
                    System.assertEquals(2,m.get(full));
                }
            }
        }`,
	})
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			said := runProgram(t, root, bound, bound)
			for _, method := range []string{"numbers", "leftNull", "spellings"} {
				if got := said["IdentityControls."+method]; !slices.Equal(got, []string{"ends pass"}) {
					t.Errorf("%s: %q", method, got)
				}
			}
		})
	}
}
