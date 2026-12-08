#!/usr/bin/env python3
"""Generate isolated, capture-only Salesforce DX projects. No org access."""
import argparse
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
VERSIONS = ("62.0", "67.0")
NAMESPACE = "gladens004"  # Same namespaced scratch configuration as approval_namespace.
METADATA = "My_Process.approvalProcess-meta.xml"

# Each tuple supplies a method label, an Account.Name, and an optional selector.
# The same probe runs the default and allOrNone=false overloads on fresh records.
CASES = {
    "active": [
        ("matched", "First", None),
        ("prefixed", "First", "Account_My_Process"),
        ("byId", "First", "definitionId"),
        ("directId", "First", "directId"),
        ("byId15", "First", "definitionId15"),
        ("developerName", "First", "My_Process"),
        ("fullName", "First", "Account.My_Process"),
        ("namespaceInPlainOrg", "First", f"{NAMESPACE}__My_Process"),
    ],
    "inactive": [("unnamed", "First", None), ("named", "First", "My_Process")],
    "false": [("unnamed", "First", None), ("named", "First", "My_Process")],
    "two": [("secondIsTrue", "First", None), ("firstNamed", "First", "My_Process"),
            ("secondNamed", "First", "Second_Process")],
    "field": [("matches", "First", None), ("misses", "Other", None)],
    "fields": [(name, value, None) for name, value in (
        ("matchesFirst", "First"), ("matchesSecond", "Second"), ("matchesNeither", "Other"))],
    "none": [("withoutMetadata", "First", None)],
    "different": [("unnamed", "First", None), ("named", "First", "My_Process")],
    "namespace": [
        ("unnamed", "First", None),
        ("developerName", "First", "My_Process"),
        ("qualifiedName", "First", f"{NAMESPACE}__My_Process"),
        ("objectPrefixed", "First", "Account_My_Process"),
    ],
}

STATES = tuple(CASES)

NONOWNER = """        Profile standard = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
        String uniqueName = String.valueOf(DateTime.now().getTime()) + '.' + Crypto.getRandomInteger();
        User other = new User(ProfileId=standard.Id, LastName='Approval Probe', Alias='approbe',
            Username='ap.' + uniqueName + '@example.invalid', Email='probe@example.invalid',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8',
            LanguageLocaleKey='en_US');
        insert other;
        String observed;
        System.runAs(new User(Id=UserInfo.getUserId())) {
            observed = ApprovalLookup.submit('First', null, other.Id, PARTIAL);
        }
        System.assert(false, 'APPROVAL_ROW|' + observed);"""


def write_project(root, api, state):
    root.mkdir(parents=True, exist_ok=False)
    config = {"name": "ApprovalLookup", "packageDirectories": [{"path": "force-app", "default": True}],
              "namespace": NAMESPACE if state == "namespace" else "", "sourceApiVersion": api}
    (root / "sfdx-project.json").write_text(json.dumps(config, indent=2) + "\n")
    default = root / "force-app/main/default"
    classes = default / "classes"
    classes.mkdir(parents=True)
    companion = (f'<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata">'
                 f'<apiVersion>{api}</apiVersion><status>Active</status></ApexClass>\n')
    apex = {"ApprovalLookup": (HERE / "ApprovalLookup.cls").read_text()}
    methods = []
    for name, account, selector in CASES[state]:
        selector_arg = f"'{selector}'" if selector else "null"
        for suffix, partial in (("Default", "false"), ("Partial", "true")):
            methods.append(f"""    @IsTest static void {name}{suffix}() {{
        String observed = ApprovalLookup.submit('{account}', {selector_arg}, null, {partial});
        System.assert(false, 'APPROVAL_ROW|' + observed);
    }}""")
    if state in ("active", "none"):
        apex["ApprovalLookupSetupTest"] = (HERE / "ApprovalLookupSetupTest.cls").read_text()
    if state == "active":
        for suffix, partial in (("Default", "false"), ("Partial", "true")):
            methods.append(f"""    @IsTest static void owner{suffix}() {{
        String observed = ApprovalLookup.submit('First', null, UserInfo.getUserId(), {partial});
        System.assert(false, 'APPROVAL_ROW|' + observed);
    }}""")
            methods.append(f"""    @IsTest static void nonowner{suffix}() {{
{NONOWNER.replace("PARTIAL", partial)}
    }}""")
    apex["ApprovalLookupTest"] = ("@IsTest\nprivate class ApprovalLookupTest {\n" +
                                  "\n\n".join(methods) + "\n}\n")
    for cls, body in apex.items():
        (classes / f"{cls}.cls").write_text(body)
        (classes / f"{cls}.cls-meta.xml").write_text(companion)

    if state == "none":
        return
    processes = default / "approvalProcesses"
    processes.mkdir()
    template = (HERE / ("Account." + METADATA)).read_text()
    object_name = "Contact" if state == "different" else "Account"
    process = template
    if state in ("false", "two"):
        process = process.replace("<formula>TRUE</formula>", "<formula>FALSE</formula>")
    if state in ("field", "fields"):
        process = template.replace("<formula>TRUE</formula>", """<criteriaItems>
        <field>Account.Name</field><operation>equals</operation><value>First</value>
    </criteriaItems>""")
    if state == "inactive":
        process = process.replace("<active>true</active>", "<active>false</active>")
    (processes / (object_name + "." + METADATA)).write_text(process)
    if state in ("two", "fields"):
        process = process.replace(">FALSE<", ">TRUE<").replace(">First<", ">Second<")
        process = process.replace(">My Process<", ">Second Process<")
        (processes / "Account.Second_Process.approvalProcess-meta.xml").write_text(process)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path, help="parent directory for API/state projects")
    parser.add_argument("--api", choices=VERSIONS)
    parser.add_argument("--state", choices=STATES)
    args = parser.parse_args()
    for api in (args.api,) if args.api else VERSIONS:
        for state in (args.state,) if args.state else STATES:
            write_project(args.output / api / state, api, state)
