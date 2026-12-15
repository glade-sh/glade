package apextest

import (
	"path/filepath"
	"testing"
)

// Native rows call.NamedCredentials.* and call.UserProfiles.* (APIs 62/67):
// a data-siloed test reaches no ConnectApi service. With SeeAllData=true the
// org service runs natively; Glade keeps its local dispatch for that case.
func TestRunProjectConnectApiIdentityUsesBuiltinDispatch(t *testing.T) {
	project := newSalesforceSurfaceProject(t, `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	project.writeClass("ConnectApiIdentityTest", `
@isTest(SeeAllData=true) private class ConnectApiIdentityTest {
  @isTest static void testNamedCredentials() {
    ConnectApi.ExternalCredentialInput eci = new ConnectApi.ExternalCredentialInput();
    ConnectApi.ExternalCredential ec = ConnectApi.NamedCredentials.createExternalCredential(eci);
    System.assertNotEquals(null, ec);
    ConnectApi.NamedCredentialInput nci = new ConnectApi.NamedCredentialInput();
    ConnectApi.NamedCredential nc = ConnectApi.NamedCredentials.createNamedCredential(nci);
    System.assertNotEquals(null, nc);
    System.assertNotEquals(null, ConnectApi.NamedCredentials.getNamedCredentials());
    System.assertNotEquals(null, ConnectApi.NamedCredentials.getExternalCredential('e1'));
  }

  @isTest static void testUserProfiles() {
    ConnectApi.UserProfile p = ConnectApi.UserProfiles.getUserProfile('i', '005-user');
    System.assertNotEquals(null, p);
    System.assertNotEquals(null, ConnectApi.UserProfiles.getPhoto('i', '005-user'));
    ConnectApi.Photo uploadedPhoto = ConnectApi.UserProfiles.setPhoto(
      'i', '005-user', new ConnectApi.BinaryInput(Blob.valueOf('bytes'), 'image/png', 'avatar.png'));
    System.assertNotEquals(null, uploadedPhoto);
    ConnectApi.Photo versionedPhoto = ConnectApi.UserProfiles.setPhoto('i', '005-user', 'fileId', 1);
    System.assertNotEquals(null, versionedPhoto);
    ConnectApi.UserProfiles.deletePhoto('i', '005-user');
  }
}
`)

	run := project.run()
	if got := run.Summary(); got.Total != 2 || got.Passed != 2 {
		t.Fatalf("summary = %#v cases=%#v problem=%#v", got, run.Suites[0].Cases, run.Suites[0].Cases[0].Problem)
	}
}

func TestRunProjectConnectApiManagedContentUsesBuiltinDispatch(t *testing.T) {
	project := newSalesforceSurfaceProject(t, `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	project.writeClass("ConnectApiManagedContentTest", `
@isTest(SeeAllData=true) private class ConnectApiManagedContentTest {
  @isTest static void testGetAllManagedContent() {
    ConnectApi.ManagedContentVersionCollection result =
      ConnectApi.ManagedContent.getAllManagedContent(null, 0, 1, 'en_US', 'News');
    System.assertEquals(1, result.items.size());
  }

  @isTest static void testGetManagedContentByContentKeys() {
    ConnectApi.ManagedContentVersionCollection result =
      ConnectApi.ManagedContent.getManagedContentByContentKeys(
        null, new List<String>{ 'home-hero' }, 0, 1, 'en_US', 'News', false);
    System.assertEquals('home-hero', result.items[0].contentKey);
  }
}
`)

	run := project.run()
	if got := run.Summary(); got.Total != 2 || got.Passed != 2 {
		t.Fatalf("summary = %#v cases=%#v problem=%q", got, run.Suites[0].Cases, firstRunProblem(run))
	}
}

func TestRunProjectSfsqlquerySqlStatementMockPage(t *testing.T) {
	const service = `
public class MockSqlService {
  public static sfsqlquery.SqlRowIterator execute() {
    return sfsqlquery.SqlStatement.create('select label, number from LocalFixture', 'default')
      .withWorkloadName('owned-test').execute();
  }
}
`
	const testClass = `
@isTest private class MockSqlServiceTest {
  @isTest static void readsMockPage() {
    sfsqlquery.SqlTester.clearMocks();
    ConnectApi.QuerySqlMetadataItem label = new ConnectApi.QuerySqlMetadataItem();
    label.name = 'label';
    ConnectApi.QuerySqlMetadataItem numberColumn = new ConnectApi.QuerySqlMetadataItem();
    numberColumn.name = 'number';
    sfsqlquery.SqlTester.setMockMetadata(new List<ConnectApi.QuerySqlMetadataItem>{label, numberColumn});
    ConnectApi.QuerySqlRow first = new ConnectApi.QuerySqlRow();
    first.row = new List<Object>{'first', 7};
    ConnectApi.QuerySqlRow second = new ConnectApi.QuerySqlRow();
    second.row = new List<Object>{'second', null};
    sfsqlquery.SqlTester.setMockRows(new List<ConnectApi.QuerySqlRow>{first, second});

    sfsqlquery.SqlRowIterator rows = MockSqlService.execute();
    System.assertEquals(new List<String>{'label', 'number'}, rows.getColumnNames());
    System.assertEquals('number', rows.getMetadata().get(1).name);
    System.assert(rows.hasNext());
    sfsqlquery.Row firstRow = rows.next();
    System.assertEquals('first', firstRow.getObject('label'));
    System.assertEquals(7, firstRow.getObject(1));
    System.assert(rows.hasNext());
    sfsqlquery.Row secondRow = rows.next();
    System.assertEquals('second', secondRow.getObject('label'));
    System.assertEquals(null, secondRow.getObject('number'));
    System.assertEquals(false, rows.hasNext());
  }

  @isTest static void readsEmptyMockPage() {
    sfsqlquery.SqlTester.clearMocks();
    ConnectApi.QuerySqlMetadataItem column = new ConnectApi.QuerySqlMetadataItem();
    column.name = 'label';
    sfsqlquery.SqlTester.setMockMetadata(new List<ConnectApi.QuerySqlMetadataItem>{column});
    sfsqlquery.SqlTester.setMockRows(new List<ConnectApi.QuerySqlRow>());
    sfsqlquery.SqlRowIterator rows = MockSqlService.execute();
    System.assertEquals('label', rows.getColumnNames().get(0));
    System.assertEquals(false, rows.hasNext());
  }
}
`
	for _, version := range []string{"67.0", "68.0"} {
		t.Run(version, func(t *testing.T) {
			project := newSalesforceSurfaceProject(t, `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
			project.writeClass("MockSqlService", service)
			project.writeClass("MockSqlServiceTest", testClass)
			meta := `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + version + `</apiVersion><status>Active</status></ApexClass>`
			for _, class := range []string{"MockSqlService", "MockSqlServiceTest"} {
				writeFile(t, filepath.Join(project.root, "force-app/main/classes", class+".cls-meta.xml"), meta)
			}
			run := project.run()
			if got := run.Summary(); got.Total != 2 || got.Passed != 2 {
				t.Fatalf("API %s summary = %#v, first problem = %q", version, got, firstRunProblem(run))
			}
		})
	}
}
