"""Materialize one synthetic SFDX project for a record-type picklist capture.

From this directory, for each API and shape in cases.tsv, run

    python3 prepare.py "$API" "$SHAPE" "$NEW_DIRECTORY"
    cd "$NEW_DIRECTORY"
    sf project deploy start --source-dir force-app --target-org "$SCRATCH" --api-version "$API" --json > deploy.json

Use a fresh authorized Developer scratch org per independent shape. Capture any
deployment rejection. On success run

    sf apex run --file observe.apex --target-org "$SCRATCH" --api-version "$API" --json > anonymous.json
    sf apex run test --class-names ChoiceProbeTest --synchronous --target-org "$SCRATCH" --api-version "$API" --json > named.json

Use the OBS rows from the anonymous debug output and named assertion messages.
The assertions carry the observations and deliberately fail. Each named method
captures one operation and selector under Admin or Standard; each anonymous run
captures the same operations under the current user. Keep only sanitized rows.

Each SHAPE is independent so a metadata rejection cannot suppress other observations.
The "inactive" shape submits an inactive option as FirstKind's default. To also
measure deactivation after deployment, deploy "conflict" first, then "inactive"
into that same scratch org. Retrieve the metadata and rerun after each accepted
deployment to distinguish removal of the default from runtime filtering.
"""

import argparse
import json
from pathlib import Path
from textwrap import indent
from xml.etree import ElementTree as ET

SHAPES = (
    "rt-only", "field-only", "conflict", "restricted", "global",
    "multi", "multi-many", "inactive", "master",
)
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("api", choices=("62.0", "67.0", "68.0"))
parser.add_argument("shape", choices=SHAPES)
parser.add_argument("directory", type=Path)
args = parser.parse_args()
root = args.directory
root.mkdir(parents=True, exist_ok=False)
package = root / "force-app/main/default"
object_name = "ChoiceProbe__c"
object_path = package / "objects" / object_name
ns = "http://soap.sforce.com/2006/04/metadata"
choices = ("FieldChoice", "FirstChoice", "SecondChoice", "ExtraChoice")


def metadata(tag):
    return ET.Element(tag, xmlns=ns)


def add(parent, **fields):
    for tag, value in fields.items():
        ET.SubElement(parent, tag).text = str(value).lower() if isinstance(value, bool) else value


def save(path, xml):
    path.parent.mkdir(parents=True, exist_ok=True)
    ET.indent(xml)
    ET.ElementTree(xml).write(path, encoding="UTF-8", xml_declaration=True)


def populate(values, tag):
    for choice in choices:
        value = ET.SubElement(values, tag)
        add(value, fullName=choice, default=choice == "FieldChoice" and args.shape != "rt-only")
        if args.shape == "inactive" and choice == "FirstChoice":
            add(value, isActive=False)
        add(value, label=choice)


(root / "sfdx-project.json").write_text(json.dumps({
    "packageDirectories": [{"path": "force-app", "default": True}],
    "sourceApiVersion": args.api,
}))
(root / "project-scratch-def.json").write_text(json.dumps({"orgName": "Picklist probe", "edition": "Developer"}))

obj = metadata("CustomObject")
add(obj, deploymentStatus="Deployed", label="Choice Probe")
add(ET.SubElement(obj, "nameField"), label="Name", type="Text")
add(obj, pluralLabel="Choice Probes", sharingModel="ReadWrite")
save(object_path / (object_name + ".object-meta.xml"), obj)

multi = args.shape.startswith("multi")
field = metadata("CustomField")
add(field, fullName="Choice__c", label="Choice", required=False, type="MultiselectPicklist" if multi else "Picklist")
value_set = ET.SubElement(field, "valueSet")
add(value_set, restricted=args.shape in ("global", "restricted"))
if args.shape == "global":
    add(value_set, valueSetName="ProbeChoices")
    global_values = metadata("GlobalValueSet")
    populate(global_values, "customValue")
    add(global_values, masterLabel="Probe Choices", sorted=False)
    save(package / "globalValueSets/ProbeChoices.globalValueSet-meta.xml", global_values)
else:
    values = ET.SubElement(value_set, "valueSetDefinition")
    add(values, sorted=False)
    populate(values, "value")
if multi:
    add(field, visibleLines="3")
save(object_path / "fields/Choice__c.field-meta.xml", field)

for kind, preferred in (("FirstKind", "FirstChoice"), ("SecondKind", "SecondChoice")):
    record_type = metadata("RecordType")
    add(record_type, fullName=kind, active=True, label=kind)
    allowed = ET.SubElement(record_type, "picklistValues")
    add(allowed, picklist="Choice__c")
    for choice in choices:
        preferred_value = (choice == preferred and args.shape != "field-only") or (
            args.shape == "multi-many" and choice == "ExtraChoice"
        )
        add(ET.SubElement(allowed, "values"), fullName=choice, default=preferred_value)
    save(object_path / f"recordTypes/{kind}.recordType-meta.xml", record_type)

for profile_name, default_kind in (("Admin", "FirstKind"), ("Standard", "SecondKind")):
    profile = metadata("Profile")
    add(profile, custom=False)
    add(ET.SubElement(profile, "fieldPermissions"), editable=True, field=object_name + ".Choice__c", readable=True)
    add(ET.SubElement(profile, "objectPermissions"), allowCreate=True, allowDelete=True, allowEdit=True,
        allowRead=True, modifyAllRecords=False, object=object_name, viewAllRecords=False)
    if args.shape != "master" or profile_name != "Standard":
        for kind in ("FirstKind", "SecondKind"):
            add(ET.SubElement(profile, "recordTypeVisibilities"), default=kind == default_kind,
                recordType=object_name + "." + kind, visible=True)
    save(package / f"profiles/{profile_name}.profile-meta.xml", profile)

source = Path(__file__).with_name("observe.apex").read_text()
selectors = ("FirstKind", "SecondKind", "Master", "omitted")
operations = ("constructor", "loadDefaults", "assigned")


def apex_list(values):
    return "new List<String>{" + ", ".join(repr(v) for v in values) + "}"


(root / "observe.apex").write_text(
    "List<String> selectors = " + apex_list(selectors) + ";\n" +
    "List<String> operations = " + apex_list(operations) + ";\n" + source
)
tests = ["""@IsTest private class ChoiceProbeTest {
    static User standardActor() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        return new User(ProfileId=p.Id, LastName='Probe', Alias='rttest',
            Email='probe@example.invalid', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US',
            LocaleSidKey='en_US', TimeZoneSidKey='America/New_York',
            Username=EncodingUtil.convertToHex(Crypto.generateAesKey(128)) + '@example.invalid');
    }
    static void observe(List<String> selectors, List<String> operations) {
""" + indent(source, "        ") + "    }"]
for selector in selectors:
    for operation in operations:
        call = f"observe({apex_list([selector])}, {apex_list([operation])});"
        tests.append(f"    @IsTest static void admin_{selector}_{operation}() {{ {call} }}")
        tests.append(f"    @IsTest static void std_{selector}_{operation}() {{ System.runAs(standardActor()) {{ {call} }} }}")
tests.append("}")
class_xml = metadata("ApexClass")
add(class_xml, apiVersion=args.api, status="Active")
save(package / "classes/ChoiceProbeTest.cls-meta.xml", class_xml)
(package / "classes/ChoiceProbeTest.cls").write_text("\n".join(tests) + "\n")
