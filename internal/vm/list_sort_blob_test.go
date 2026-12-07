package vm

import "testing"

func TestListSortBlobDefaultOrderThrowsListException(t *testing.T) {
	t.Run("comparator and empty list", testListSortBlobWithComparator)

	program, err := CompileAnonymous(`
		List<Blob> values = new List<Blob>{Blob.valueOf('b'), Blob.valueOf('a')};
		Boolean caught = false;
		try {
			values.sort();
		} catch (Exception ex) {
			System.assertEquals('System.ListException', ex.getTypeName());
			System.assertEquals('One or more of the items in this list is not Comparable.', ex.getMessage());
			caught = true;
		}
		System.assert(caught, 'Blob sort returned without throwing');
	`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestListSortSingleBlobAmongOtherTypesKeepsTypeNameOrder(t *testing.T) {
	for _, order := range []string{"Blob.valueOf('b'), Date.newInstance(2040, 1, 2)", "Date.newInstance(2040, 1, 2), Blob.valueOf('b')"} {
		program, err := CompileAnonymous(`
			List<Object> values = new List<Object>{` + order + `};
			values.sort();
			System.assert(values[0] instanceof Blob, 'Blob should sort first');
			System.assert(values[1] instanceof Date, 'Date should sort second');
		`)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := New(nil).Execute(program); err != nil {
			t.Fatalf("%s: %v", order, err)
		}
	}
}

func testListSortBlobWithComparator(t *testing.T) {
	compare, err := CompileAnonymous(`return left.toString().compareTo(right.toString());`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name:       "BlobTextOrder",
		Interfaces: []string{"Comparator<Blob>"},
		Methods: map[string]Method{
			"compare": {
				Name:       "BlobTextOrder.compare",
				ClassName:  "BlobTextOrder",
				ReturnType: "Integer",
				Params:     []Param{{Name: "left", Type: "Blob"}, {Name: "right", Type: "Blob"}},
				Program:    compare,
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous(`
		List<Blob> values = new List<Blob>();
		values.sort();
		values.add(Blob.valueOf('b'));
		values.add(Blob.valueOf('a'));
		values.sort(new BlobTextOrder());
		System.assertEquals('a', values[0].toString());
		System.assertEquals('b', values[1].toString());
	`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
