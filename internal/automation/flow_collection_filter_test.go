package automation

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// The retrieved spelling is collectionProcessorType. A sort of values has no field, and no
// captured rows; it is named as left out.
func TestCollectionFilterAndSortAreRead(t *testing.T) {
	flow := func(kind, conditions string) Index {
		path := filepath.Join(t.TempDir(), "Pick.flow-meta.xml")
		writeWorkflowTestFile(t, path, `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><processType>AutoLaunchedFlow</processType><status>Active</status>
<collectionProcessors><name>Some</name><elementSubtype>`+kind+`</elementSubtype><label>Some</label><assignNextValueToReference>currentItem_Some</assignNextValueToReference><collectionProcessorType>`+kind+`</collectionProcessorType><collectionReference>All</collectionReference>`+conditions+`<connector><targetReference>Drop</targetReference></connector></collectionProcessors>
<recordLookups><name>All</name><getFirstRecordOnly>false</getFirstRecordOnly><object>Widget__c</object><storeOutputAutomatically>true</storeOutputAutomatically><connector><targetReference>Some</targetReference></connector></recordLookups>
<recordDeletes><name>Drop</name><inputReference>Some</inputReference></recordDeletes>
<start><object>Gadget__c</object><triggerType>RecordAfterSave</triggerType><recordTriggerType>Create</recordTriggerType><connector><targetReference>All</targetReference></connector></start>
<variables><name>currentItem_Some</name><dataType>SObject</dataType><isCollection>false</isCollection><objectType>Widget__c</objectType></variables></Flow>`)
		idx, err := LoadProject(project.Project{FlowFiles: []string{path}})
		if err != nil {
			t.Fatal(err)
		}
		return idx
	}
	filter := flow("FilterCollectionProcessor", `<conditionLogic>1 AND NOT(2)</conditionLogic><conditions><leftValueReference>currentItem_Some.Name</leftValueReference><operator>EqualTo</operator><rightValue><stringValue>a</stringValue></rightValue></conditions><conditions><leftValueReference>currentItem_Some.Name</leftValueReference><operator>EqualTo</operator><rightValue><stringValue>b</stringValue></rightValue></conditions>`)
	if dropped := filter.Dropped(); len(dropped) != 0 {
		t.Errorf("filter: %#v", dropped)
	}
	for _, part := range flow("SortCollectionProcessor", `<limit>2</limit><sortOptions><doesPutEmptyStringAndNullFirst>false</doesPutEmptyStringAndNullFirst><sortField>Name</sortField><sortOrder>Asc</sortOrder></sortOptions>`).Dropped() {
		if part.Element == "Some" {
			t.Errorf("sort: %#v", part)
		}
	}
	named := false
	for _, part := range flow("SortCollectionProcessor", `<sortOptions><sortOrder>Asc</sortOrder></sortOptions>`).Dropped() {
		named = named || part.Element == "Some" && part.Effect == DropElement
	}
	if !named {
		t.Error("the sort of values is not named")
	}
}
