#!/usr/bin/env python3
"""Pack the owned feature-profile, messaging campaign and auth-flow describe observations for runtime use.

Field versions come from the gift, docgen and auth-flow bisect captures.
Auth-flow rows cover standard catalog objects no profile describe owns, so
version-bisect/authflow-cases.json is their field inventory; their describes
stay in the standard catalog. REST-only field membership is packed separately
for REST describes and does not establish Apex source or runtime behavior.
"""
import argparse
import csv
import io
import gzip
import json
import re
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CAPTURE = ROOT / "internal/apextest/testdata/conformance/standard_describe_profiles/b5b9_feature_objects"
OUTPUT = ROOT / "internal/storage/standard_feature_describes.json.gz"
# Keep large route-specific sections out of the common startup decode.
REST_CATALOGS_OUTPUT = ROOT / "internal/storage/standard_rest_catalogs.json.gz"
CATALOG_FIELDS_OUTPUT = ROOT / "internal/storage/standard_apex_describe_catalog_fields.json.gz"
PROFILES = ("npc-min", "npc-references", "docgen-min", "publicsector", "template")
APIS = tuple(f"{n}.0" for n in range(62, 68))
AUTHFLOW_APIS = tuple(f"{n}.0" for n in range(50, 69))
VERSION_BISECTS = ("gift-bisect", "doc-bisect", "authflow-bisect", "reg-bisect")

# The messaging_campaign_presence packet captures MessagingSession: per-API
# source and REST membership for the campaign reference, dynamic-query
# membership, its describe facets, and custom-field compile routes. The
# object's full describe is not part of the packet, so it never enters the
# objects section that overrides the standard catalog entry.
MESSAGING = ROOT / "internal/apextest/testdata/conformance/messaging_campaign_presence"
KNOWLEDGE = ROOT / "internal/apextest/testdata/conformance/knowledge_version_fields"
APEX_SCHEMA = ROOT / "internal/vm/testdata/conformance/g2-schema-api"
MESSAGING_OBJECT = "MessagingSession"
MESSAGING_CLASS_PREFIX = {
    "custom-project": "MsgCustom",
    "custom-adjacent-project": "MsgAdjacent",
    "custom-versions-project": "MsgAdjacent",
    "routes-project": "MsgRoute",
}


def pack_apex_schema_capture():
    """Keep saved-test describe and SOQL observations independent of source membership."""
    observations = {}
    source_versions = {}
    floor, ceiling = checked_window()
    apis = {f"{n}.0" for n in range(floor, ceiling + 1)}

    def record(mapping, key, value):
        if mapping.setdefault(key, value) != value:
            raise ValueError(f"conflicting schema observations for {key}")

    with (APEX_SCHEMA / "org.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            api, obj, field, surface, observed = (row[k] for k in ("api", "object", "field", "surface", "observed"))
            if api not in apis:
                raise ValueError(f"schema API outside capture window: {row}")
            if surface == "source":
                present = json.loads(observed)
                if type(present) is not bool:
                    raise ValueError(f"invalid source membership: {row}")
                record(source_versions.setdefault(obj, {}).setdefault(field, {}), api, present)
                continue
            record_data = observations.setdefault(obj.lower(), {}).setdefault(api, {}).setdefault(field.lower(), {})
            if surface == "access":
                if not observed.startswith("System.SObjectException: Invalid field "):
                    raise ValueError(f"unexpected field access observation: {row}")
                record(record_data, "access", False)
            elif surface == "object-query":
                if not observed.startswith("System.QueryException: sObject type "):
                    raise ValueError(f"unexpected object query observation: {row}")
                record(record_data, "dynamicQuery", False)
            elif surface == "inline-select" or surface.startswith("dynamic-"):
                if observed != "ok" and not observed.startswith("System.QueryException: No such column "):
                    raise ValueError(f"unexpected query observation: {row}")
                record(record_data, "inlineQuery" if surface == "inline-select" else "dynamicQuery", observed == "ok")
            else:
                property_name = "present" if surface == "describe" else surface
                if property_name not in ("present", "accessible", "createable", "referenceTo", "namePointing", "relationshipOrder", "searchPrefilterable"):
                    raise ValueError(f"unknown describe observation: {row}")
                value = json.loads(observed)
                if property_name == "relationshipOrder":
                    value = {"value": value}
                record(record_data, property_name, value)
    add_schema_supplements(observations)
    # The assigned Contract probe verifies the three persisted lookup values
    # before querying all six orderings. A describe alone cannot establish
    # dynamic access or write support.
    contract_lookups = MESSAGING.parent / "historical_lookup_debug/contract-pricebook-lookup.tsv"
    with contract_lookups.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            if row["entry"] != "OracleNullOrder05.Contract_Pricebook2Id" or row["outcome"] != "Pass":
                raise ValueError("unexpected Contract lookup outcome")
            events = dict(line.split("|", 1) for line in json.loads(row["debug_json"]))
            if json.loads(events["SETUP"])["state"] != "ready":
                continue
            order = json.loads(events["ORDER"])
            if set(order) != {"ASC", "DESC", "NULLS FIRST", "NULLS LAST", "DESC NULLS FIRST", "DESC NULLS LAST"}:
                raise ValueError("incomplete Contract lookup order")
            captured = observations["contract"][row["api"]]["pricebook2id"]
            if "field" not in captured:
                raise ValueError("missing persisted Contract lookup descriptor")
            record(captured, "stored", True)
            record(captured, "dynamicQuery", True)
    # The setup probes assigned these lookups through SObject.put and went on
    # to insert the child, so the field accepts writes as well as describes.
    with (APEX_SCHEMA / "stored-lookups.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            captured = observations[row["object"].lower()][row["api"]][row["field"].lower()]
            if "field" not in captured:
                raise ValueError(f"missing assigned lookup descriptor: {row}")
            record(captured, "stored", True)
            record(captured, "dynamicQuery", True)
    inputs = ROOT / "internal/apextest/testdata/conformance/saved_lookup_inputs/inputs.tsv"
    with inputs.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            facets = json.loads(row["observation"])
            if facets is None:
                continue
            display_type, create, update, nillable, defaulted, _, _ = facets
            fields = observations.setdefault(row["object"].lower(), {}).setdefault(row["api"], {})
            entry = fields.setdefault(row["field"].lower(), {})
            record(entry, "input", {"displayType": display_type, "createable": create,
                                    "updateable": update, "nillable": nillable,
                                    "defaultedOnCreate": defaulted})
    # The standard lookup follow-up created AlternativePaymentMethod at
    # APIs 51–53 by supplying only required, non-defaulted describe fields.
    # The g3fix_058_controls inserts establish that Status was required and
    # stayed missing even when constructor defaults were loaded.
    for api in ("51.0", "52.0", "53.0"):
        fields = observations.setdefault("alternativepaymentmethod", {}).setdefault(api, {})
        record(fields.setdefault("status", {}), "input",
               {"displayType": "PICKLIST", "createable": True, "nillable": False,
                "defaultedOnCreate": False})
    with inputs.with_name("contact-point-diagnostics.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            obj = row["method"].removeprefix("diag").lower()
            fields = observations.setdefault(obj, {}).setdefault(row["api"], {})
            # The builder diagnostics measured field type, createability,
            # nillability and defaulted-on-create for each named field.
            for field, detail in json.loads(row["observation"]).items():
                if field in ("crud", "keys", "insert"):
                    continue
                kind, create, nillable, defaulted = detail[:4]
                record(fields.setdefault(field.lower(), {}), "input",
                       {"displayType": kind, "createable": create,
                        "nillable": nillable, "defaultedOnCreate": defaulted})
    parents = inputs.parent.parent / "conversation_parent_inputs" / "org.tsv"
    with parents.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            if (row["object"] not in ("ConversationEntry", "MessagingEndUser") or
                    row["field_creatable"] != "true" or row["nillable"] != "false"):
                continue
            fields = observations.setdefault(row["object"].lower(), {}).setdefault(row["api"], {})
            record(fields.setdefault(row["field"].lower(), {}), "input",
                   {"displayType": row["type"], "createable": True,
                    "updateable": row["field_updatable"] == "true",
                    "nillable": False, "defaultedOnCreate": row["defaulted"] == "true"})
    feed_queries = inputs.parent.parent / "feed_parent_targets" / "query-controls.tsv"
    with feed_queries.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            outcome = json.loads(row["debug_json"])[-1]
            if not outcome.startswith("QUERY|"):
                continue
            error_type, message = json.loads(outcome.removeprefix("QUERY|"))
            obj, variant = row["entry"].removeprefix("FeedAccess.query").rsplit("_", 1)
            field = ""
            missing = re.match(r"No such column '([^']+)' on entity '([^']+)'", message)
            if missing and variant == "5" and missing[2] == obj:
                # Variant 5 uses a CreatedDate predicate.
                field = missing[1].lower()
            elif not message.startswith(f"sObject type '{obj}' is not supported."):
                raise ValueError(f"unexpected saved query diagnostic: {row['entry']}")
            if row["outcome"] != "Pass" or error_type != "System.QueryException":
                raise ValueError(f"unexpected saved query outcome: {row['entry']}")
            fields = observations.setdefault(obj.lower(), {}).setdefault(row["api"], {})
            record(fields.setdefault(field, {}), "defaultQueryError", message)
    # The count controls record the object access vector before running COUNT().
    permissions = ("isAccessible", "isCreateable", "isUpdateable", "isDeletable", "isQueryable", "isSearchable")
    with feed_queries.with_name("count-controls.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            messages = json.loads(row["debug_json"])
            if row["outcome"] != "Pass":
                raise ValueError(f"unexpected count outcome: {row['entry']}")
            if messages == ['OBJECT|"absent"']:
                continue
            access, outcome = messages
            flags = json.loads(access.removeprefix("ACCESS|"))
            # The accessible Account is the ordinary positive control.
            if all(flags) and outcome == "COUNT|0":
                continue
            obj = row["entry"].removeprefix("FeedAccess.count").lower()
            fields = observations.setdefault(obj, {}).setdefault(row["api"], {})
            entry = fields.setdefault("", {})
            record(entry, "objectPermissions", dict(zip(permissions, flags, strict=True)))
            if outcome.startswith("QUERY|"):
                kind, message = json.loads(outcome.removeprefix("QUERY|"))
                record(entry, "defaultCountError", {"type": kind.removeprefix("System."), "message": message})
    with parents.with_name("attachment-seed.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            defaulted, described, blank, loaded, blank_set, loaded_set = json.loads(row["observation"])
            inp = observations["conversationentry"][row["api"]]["hasattachments"]["input"]
            if (defaulted != inp["defaultedOnCreate"] or type(described) is not bool or
                    described != loaded or blank is not None or blank_set or not loaded_set):
                raise ValueError(f"inconsistent attachment checkbox observations: {row}")
            record(inp, "checkboxDefault", described)
    return observations, source_versions


def add_schema_supplements(observations):
    for obj, fields in json.loads((APEX_SCHEMA / "supplemental-fields.json").read_text()).items():
        for field in fields:
            for entries in observations.get(obj.lower(), {}).values():
                captured = entries.get(field["apiName"].lower())
                if captured is not None and captured.get("present"):
                    captured["field"] = field


def pack_lookup_schema_capture():
    """Describe membership and reference targets in the messaging-enabled Developer shape."""
    captures = {}
    stored = set()
    relationship_orders = {}
    invalid_access = set()
    for family in ("rule", "service", "staff", "staff_retry"):
        path = MESSAGING.parent / f"nulls_order_{family}_lookup" / "org.tsv"
        with path.open(newline="") as source:
            for row in csv.DictReader(source, delimiter="\t"):
                obs = json.loads(row["observation"])
                obj, field, api = row["object"].lower(), row["field"].lower(), row["api"]
                if "referenceTo" in obs:
                    value = {"present": True, "referenceTo": obs["referenceTo"]}
                elif obs == {"skip": "EXC Attempt to de-reference a null object"}:
                    value = {"present": False}
                else:
                    raise ValueError(f"unrecognized lookup describe at {path}: {row}")
                if "relationshipOrder" in obs:
                    relationship_orders[obj, field, api] = obs["relationshipOrder"]
                if "skip" not in obs:
                    stored.add((obj, field, api))
                invalid = re.fullmatch(r"EXC System.SObjectException: Invalid field (\w+) for (\w+)", obs.get("skip", ""))
                if invalid:
                    missing, owner = invalid.groups()
                    invalid_access.add((owner.lower(), missing.lower(), api))
                versions = captures.setdefault((obj, field), {})
                if versions.setdefault(api, value) != value:
                    raise ValueError(f"conflicting lookup describes for {obj}.{field} at {api}")
    schema = {}
    for (obj, field), versions in captures.items():
        # The baseline catalog already supplies fields with invariant describes.
        first = next(iter(versions.values()))
        if all(value == first for value in versions.values()):
            continue
        for api, value in versions.items():
            if (obj, field, api) in stored:
                value["stored"] = True
            if (obj, field, api) in invalid_access:
                value["access"] = False
            schema.setdefault(obj, {}).setdefault(api, {})[field] = value
    add_schema_supplements(schema)
    # Synthetic describes need the observed order to distinguish null from
    # their default of zero. Existing catalog fields keep their own facets.
    for (obj, field, api), order in relationship_orders.items():
        entry = schema.get(obj, {}).get(api, {}).get(field, {})
        if "field" in entry:
            entry["relationshipOrder"] = {"value": order}
    return schema


def pack_feed_parent_targets():
    source = ROOT / "internal/apextest/testdata/conformance/feed_parent_targets/org.tsv"
    targets, denied = {}, {}
    with source.open(newline="") as table:
        for row in csv.DictReader(table, delimiter="\t"):
            api = row["api"]
            names = []
            for item in row["feed_targets_createable_queryable"].split(","):
                name, flags = item.split("=")
                if flags not in ("01", "11"):
                    raise ValueError(f"unrecognized Salesforce feed target flags for {name}: {flags}")
                names.append(name)
                if flags == "01":
                    denied.setdefault(name.lower(), {})[api] = True
            if row["privacy_policy_createable"] == "false":
                denied.setdefault("privacypolicydefinition", {})[api] = True
            targets[api] = names
    return targets, denied


def messaging_rows(name):
    with (MESSAGING / name).open(newline="") as source:
        return list(csv.DictReader(source, delimiter="\t"))


def messaging_fixture_field(project, case, api):
    path = MESSAGING / project / "force-app/main/default/classes" / f"{MESSAGING_CLASS_PREFIX[project]}{case}{api[:-2]}.cls"
    if not path.exists():
        raise ValueError(f"missing messaging fixture class: {path}")
    references = re.findall(r"\.([A-Za-z][A-Za-z0-9_]*)\s*=", path.read_text())
    if len(references) != 1:
        raise ValueError(f"missing or repeated messaging field reference: {path}")
    return references[0]


def messaging_declared_fields(project):
    declared = set()
    fields = MESSAGING / project / "force-app/main/default/objects/MessagingSession/fields"
    if not fields.is_dir():
        return declared
    for path in sorted(fields.glob("*.field-meta.xml")):
        root = ET.parse(path).getroot()
        fullName = next((element.text for element in root.iter() if element.tag.split("}")[-1] == "fullName"), None)
        if fullName is None:
            raise ValueError(f"missing messaging fixture field name: {path}")
        declared.add(fullName)
    return declared


def messaging_route_pairs(name):
    rows = {}
    for row in messaging_rows(name):
        if row["route"] not in ("anonymous", "istest") or row["present"] not in ("true", "false"):
            raise ValueError(f"invalid messaging membership row: {row}")
        pair = rows.setdefault(row["api"], {})
        if row["route"] in pair:
            raise ValueError(f"repeated messaging membership row: {row}")
        pair[row["route"]] = row["present"] == "true"
    out = {}
    for api, pair in rows.items():
        if set(pair) != {"anonymous", "istest"} or pair["anonymous"] != pair["istest"]:
            raise ValueError(f"messaging membership routes differ: {name} {api}")
        out[api] = pair["anonymous"]
    return out


def normalize_captured_facets(facet):
    facet = dict(facet)
    facet["type"] = {"integer": "int"}.get(facet["type"].lower(), facet["type"].lower())
    return facet


def public_apex_describe_facet(field):
    # Keep the guidance while omitting worked examples tied to one org's setup.
    help_text = field.get("inlineHelpText") or ""
    guidance, separator, example = help_text.rpartition(" For example, in this URL:")
    if separator and re.match(r"\s+https://[^/\s]+\.salesforce-setup\.com/lightning/setup/", example):
        return {**field, "inlineHelpText": guidance.rstrip()}
    return field


def pack_network_field_map():
    # The saved Communities Network field maps in chunk-04.jsonl:494-512
    # give consecutive API 50-68 inventories. Every change was an addition.
    introduced = {
        "OptionsProfileBasedLayoutsForKnowledgeSearchEnabled": 51,
        "OptionsExperienceBundleBasedSnaOverrideEnabled": 52,
        "DeviceActEmailTemplateId": 53,
        "SelfRegMicroBatchSubErrorEmailTemplateId": 54,
        "OptionsApexCDNCachingEnabled": 55,
        "OptionsTopicFilteringForKnowledgeSearchEnabled": 55,
        "OptionsImageOptimizationCDNEnabled": 56,
        "HeadlessForgotPasswordTemplateId": 57,
        "OptionsHeadlessFrgtPswEnabled": 57,
        "OptionsLWRExperienceConnectedAppEnabled": 58,
        "OptionsLWRSearchGenerativeAnswersEnabled": 58,
        "HeadlessRegistrationTemplateId": 59,
        "OptionsExpFriendlyUrlsAsDefault": 59,
        "OptionsLWRExperienceOnManagedRuntime": 59,
        "OptionsEmbeddedLoginEnabled": 61,
        "PwdlessRegEmailTemplateId": 61,
        "OptionsAdvancedAuthForSiteEnabled": 65,
        "OptionsTwilioCallbackApiEnabled": 65,
        "OptionsPvtPagesPwdResetAccessDisabled": 67,
        "OptionsSecondaryEmailSenderEnabled": 67,
        "PendingSecondaryEmailAddress": 67,
        "VerifiedSecondaryEmailAddress": 67,
        "OptionsEmailDomainSubstitutionEnabled": 68,
    }
    projections = {
        f"{api}.0": {"presence": {field.lower(): api >= first for field, first in introduced.items()}}
        for api in range(50, 69)
    }
    # The broad catalog already contains the additions through API 65. Take
    # the newer fields' describe facets from the Communities profile captures.
    captures = ROOT / "internal/apextest/testdata/conformance"
    with gzip.open(captures / "standard_describe_profiles/P4/api67/default/describes.json.gz", "rt") as source:
        fields = {f["name"]: f for f in json.load(source)["describes"]["Network"]["fields"]}
    drift = captures / "standard_describe_api68_drift/P4-granted-rest/api68-field-facets.json"
    fields.update(json.loads(drift.read_text())["Network"])
    facets = {name.lower(): public_apex_describe_facet(fields[name])
              for name, first in introduced.items() if first >= 67}
    neighbors = []
    for name in ("g2p-074.tsv", "historical.tsv"):
        with (captures / "g2p_describe" / name).open(newline="") as source:
            neighbors.extend(csv.DictReader(source, delimiter="\t"))
    inventories = {
        row["api"]: set(row["observation"].partition(";")[0].split(","))
        for row in neighbors if row["route"] == "saved" and row["case"] == "network" and ";" in row["observation"]
    }
    all_keys = set.union(*inventories.values())
    for api, fields in inventories.items():
        if int(api.split(".")[0]) < 50:
            projections["saved/" + api] = {"presence": {name: False for name in all_keys - fields}}
    # A token can cross a source-version boundary even when the receiving
    # class cannot obtain it through its own describe field map.
    for row in neighbors:
        if row["route"] != "cross-saved" or not row["case"].startswith("network-tokens-from-"):
            continue
        api = row["api"]
        for observation in row["observation"].split(";"):
            if observation == "null":
                continue
            inaccessible = re.fullmatch(r"System\.SObjectException: Field Network\.(\w+) is inaccessible in this context", observation)
            name = (inaccessible[1] if inaccessible else observation).lower()
            if name not in all_keys:
                raise ValueError(f"unexpected Network token describe observation: {observation}")
            if name not in inventories[api]:
                table = projections[api].setdefault("tokenDescribe", {})
                allowed = inaccessible is None
                if table.setdefault(name, allowed) != allowed:
                    raise ValueError(f"conflicting Network token describe evidence for {name} at {api}")
    return projections, facets


def pack_apex_describe_order():
    directory = ROOT / "internal/apextest/testdata/conformance/schema_collection_boundaries/standard-field-order"
    projections = {}
    with (directory / "org.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            if row["keys"] != row["values"]:
                raise ValueError(f"field traversal differs between keySet and values: {row}")
            obj = projections.setdefault(row["object"].lower(), {})
            projection = obj.setdefault(row["api"], {"order": [], "presence": {}})
            if row["keys"] == "absent":
                projection["presence"][row["field"].lower()] = False
                continue
            index, before, after = row["keys"].split(":")
            projection["order"].append({
                "field": row["field"].lower(), "index": int(index),
                "before": before if before != "-" else "", "after": after if after != "-" else "",
            })
    with (directory / "field-presence.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            obj = projections.setdefault(row["object"].lower(), {})
            projection = obj.setdefault(row["api"], {"order": [], "presence": {}})
            projection["presence"][row["field"].lower()] = row["observed"] == "true"
    with (directory / "documented-field-versions.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            for version, projection in projections.get(row["object"].lower(), {}).items():
                if int(version.split(".")[0]) < int(row["since"].split(".")[0]):
                    projection["presence"][row["field"].lower()] = False
    raw = json.loads((directory / "supplemental-fields.json").read_text())
    supplements = {obj.lower(): {field["apiName"].lower(): field for field in fields} for obj, fields in raw.items()}
    field_maps = ROOT / "internal/apextest/testdata/conformance/g3fix_058_field_names/org.tsv"
    with field_maps.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            if row["object"] == "Account":  # Unchanged positive control.
                continue
            keys = json.loads(row["keys"])
            if keys != [field.lower() for field in json.loads(row["names"])]:
                raise ValueError(f"inconsistent key and value traversal: {row}")
            obj = projections.setdefault(row["object"].lower(), {})
            projection = obj.setdefault(row["api"], {"order": [], "presence": {}})
            projection["catalogOrder"] = keys
    discovery = field_maps.parent / "discovery"
    inventory_objects = {
        "ListEmail", "MessagingChannel", "MessagingEndUser", "MessagingSession", "PartyConsent",
        "WorkDemographic", "WorkOrderLineItem", "WorkforceCapacity", "WorkforceCapacityUnit",
    }
    with (discovery / "org.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            names = json.loads(row["field_names"])
            if names is None:
                continue
            object_name = row["object"].lower()
            for api in row["source_apis"].split(","):
                projection = projections.get(object_name, {}).get(api, {})
                if api in {"59.0", "61.0", "64.0", "68.0"} and projection.get("order"):
                    projection["catalogOrder"] = names
                    projection["order"].clear()
                elif row["object"] in inventory_objects:
                    obj = projections.setdefault(object_name, {})
                    projection = obj.setdefault(api, {"order": [], "presence": {}})
                    projection["catalogOrder"] = [name.lower() for name in names]
    for obj, fields in json.loads((discovery / "supplemental-fields.json").read_text()).items():
        for field in fields:
            target = supplements.setdefault(obj.lower(), {}).setdefault(field["apiName"].lower(), {})
            target.update(field)
    # These fields occur in saved Developer inventories but have no field
    # definition in the ordinary catalog. Copy their observed descriptors;
    # the saved Apex inventory still controls their availability at each API.
    saved_inventory_gaps = {
        "Campaign": {
            "HierarchyNumberOfLeads", "HierarchyNumberOfConvertedLeads", "HierarchyNumberOfContacts",
            "HierarchyNumberOfResponses", "HierarchyNumberOfOpportunities", "HierarchyNumberOfWonOpportunities",
            "HierarchyAmountAllOpportunities", "HierarchyAmountWonOpportunities", "HierarchyNumberSent",
            "HierarchyExpectedRevenue", "HierarchyBudgetedCost", "HierarchyActualCost",
        },
        "DevopsEnvironment": {"ExternalId", "Status"},
    }
    catalogs = []
    facets = {}
    baseline = ROOT / "internal/apextest/testdata/conformance/standard_describe_profiles/P0"
    for version in (62, 67):
        # The named Developer capture enumerates the whole field map. Its
        # GroupEmail and NetworkId membership differs from the broad catalog.
        with (baseline / f"api{version}/default/named-fields.tsv").open(newline="") as source:
            fields = {row["field"] for row in csv.DictReader(source, delimiter="\t")
                      if row["object"] == "CollaborationGroup" and row["object_present"] == "true"}
        if "Id" not in fields:
            raise ValueError(f"missing CollaborationGroup named field capture at API {version}")
        projection = projections.setdefault("collaborationgroup", {}).setdefault(f"{version}.0", {"order": [], "presence": {}})
        for field in ("GroupEmail", "NetworkId"):
            projection["presence"][field.lower()] = field in fields
        for shape in ("default", "granted"):
            with gzip.open(baseline / f"api{version}/{shape}/describes.json.gz", "rt") as source:
                describes = json.load(source)["describes"]
            if version == 67 and shape == "default":
                event = describes["UniversalAnomalyEvent"]
                facets[event["name"].lower()] = {
                    field["name"].lower(): public_apex_describe_facet(field) for field in event["fields"]
                }
            catalogs.append({name.lower(): value["fields"]
                             for name, value in describes.items() if name.lower() in projections})
            for obj, names in saved_inventory_gaps.items():
                for field in describes.get(obj, {}).get("fields", []):
                    if field["name"] in names:
                        by_name = facets.setdefault(obj.lower(), {})
                        by_name.setdefault(field["name"].lower(), public_apex_describe_facet(field))
    for obj, versions in projections.items():
        by_name = facets.setdefault(obj, {})
        for catalog in catalogs:
            for field in catalog.get(obj, []):
                by_name.setdefault(field["name"].lower(), public_apex_describe_facet(field))
        for projection in versions.values():
            # A captured tail gives the size of the native map. Reuse a
            # native default Developer catalog prefix only when its two
            # terminal fields and their absolute positions agree.
            tail = next((row for row in projection["order"] if not row["after"]), None)
            if tail is None or "catalogOrder" in projection:
                continue
            for catalog in catalogs:
                names = [field["name"].lower() for field in catalog.get(obj, [])]
                index = tail["index"]
                if index == 0 or len(names) <= index or names[index-1:index+1] != [tail["before"], tail["field"]]:
                    continue
                prefix = names[:index+1]
                if any(present != (field in prefix) for field, present in projection["presence"].items()):
                    continue
                projection["catalogOrder"] = prefix
                break
    # These fields are available in named Apex and absent from REST describe.
    field_defs = field_maps.parent / "field_definitions/org.tsv"
    with field_defs.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            obj, field = row["field"].lower().split(".")
            data = json.loads(row["describe"])
            if field not in map(str.lower, projections[obj][row["api"]]["catalogOrder"]):
                raise ValueError(f"field definition without observed membership: {row}")
            if facets[obj].setdefault(field, data) != data:
                raise ValueError(f"conflicting field definition: {row}")
    projections["network"], facets["network"] = pack_network_field_map()
    # The combined Commerce field maps agree across all three Apex routes.
    # Present fields come from the org definition. Apply only versioned omissions.
    industries = ROOT / "internal/apextest/testdata/conformance/standard_industries_schema/org.tsv"
    with industries.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            if row["profile"] == "combined" and row["route"] == "test-runner" and row["result"] == "field_absent":
                obj, field = row["case"].lower().split(".")
                projection = projections.setdefault(obj, {}).setdefault(row["api"], {"presence": {}})
                projection["presence"][field] = False
    return projections, supplements, facets


def merge_configured_apex_field_versions(versions):
    """Apply source-API membership to fields supplied by the org schema."""
    path = ROOT / "internal/apextest/testdata/conformance/saved_field_service_preference/org.tsv"
    selectors = {
        "TimeSheetEntry": ("Category", "ReferenceRecordId"),
        "Profile": ("PermissionsAllowDirectAgenticWriteMode",),
        "PermissionSet": ("PermissionsAllowDirectAgenticWriteMode",),
    }
    with path.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            if row["outcome"] != "Pass":
                raise ValueError(f"failed saved field observation at {row['api']}")
            for line in json.loads(row["debug_json"]):
                prefix, payload = line.split("|", 1)
                obj, count, *presence = json.loads(payload)
                if prefix != "SHAPE" or obj not in selectors:
                    raise ValueError(f"unexpected saved field observation: {line}")
                if count == "absent":
                    # Disabling Field Service removes the object. This supplies
                    # no field-level version observation.
                    continue
                fields = selectors[obj]
                if (len(presence) != len(fields) + 2 or presence[0] is not True or
                        presence[-1] is not False or any(type(value) is not bool for value in presence)):
                    raise ValueError(f"invalid saved field controls: {line}")
                for field, visible in zip(fields, presence[1:-1]):
                    by_api = versions.setdefault(obj, {}).setdefault(field, {})
                    if by_api.setdefault(row["api"], visible) != visible:
                        raise ValueError(f"conflicting observations for {obj}.{field} at {row['api']}")
    expected = {f"{v}.0" for v in range(50, 69)}
    for obj, fields in selectors.items():
        for field in fields:
            if set(versions[obj][field]) != expected:
                raise ValueError(f"incomplete saved field capture for {obj}.{field}")


def pack_saved_developer_field_details():
    path = ROOT / "internal/apextest/testdata/conformance/saved_standard_field_inventory/details/org.tsv"
    details = {}
    with path.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            first = int(row["first_api"].split(".")[0])
            last = int(row["last_api"].split(".")[0])
            field = {
                "name": row["name"],
                "type": "int" if row["type"] == "INTEGER" else row["type"].lower(),
                "length": int(row["length"]),
                "precision": int(row["precision"]),
                "scale": int(row["scale"]),
                "relationshipName": row["relationship"],
                "referenceTo": row["reference_to"].split(",") if row["reference_to"] else [],
            }
            for key, column in (("nillable", "nillable"), ("createable", "createable"),
                                ("updateable", "updateable"), ("defaultedOnCreate", "defaulted_on_create")):
                field[key] = {"true": True, "false": False}[row[column]]
            bands = details.setdefault(row["object"].lower(), {}).setdefault(row["name"].lower(), [])
            if first > last or (bands and bands[-1]["range"]["until"] > first):
                raise ValueError(f"invalid or overlapping saved field range: {row}")
            bands.append({"range": {"since": first, "until": last + 1}, "field": field})
    return details


def pack_messaging_lookup_schema(supplements):
    """Saved LiveAgent/LiveMessage tests check global describe before any query."""
    fixture = ROOT / "internal/apextest/testdata/conformance/nulls_order_existing_org_retry"
    versions = {f"{n}.0" for n in range(50, 69)}
    orders = {"NULLS FIRST", "NULLS LAST", "ASC", "DESC", "DESC NULLS LAST"}
    fields = {(r["obj"], r["field"]): {} for r in json.loads((fixture / "refs.json").read_text())}
    with (fixture / "org.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            field = fields[row["object"], row["field"]]
            api = row["api"]
            if api in field:
                raise ValueError(f"duplicate lookup observation: {row}")
            observation = json.loads(row["observation"])
            if set(observation) != {"skip"} and set(observation) != orders:
                raise ValueError(f"no runtime lookup observation: {row}")
            field[api] = observation.get("skip")

    maps = pack_lookup_schema_capture()
    for (obj, field), membership in fields.items():
        if membership.keys() != versions:
            raise ValueError(f"incomplete lookup observations: {obj}.{field}")
        if "field absent from describe" not in membership.values():
            continue
        obj, field = obj.lower(), field.lower()
        for api, reason in membership.items():
            observed = {"present": reason != "field absent from describe"}
            if reason in (None, "no existing null child", "fewer than two existing distinct parents"):
                observed["dynamicQuery"] = True
            if observed["present"] and field in supplements.get(obj, {}):
                observed["field"] = supplements[obj][field]
            maps.setdefault(obj, {}).setdefault(api, {}).setdefault(field, {}).update(observed)
    # The WorkPlan probe selects ConversationId before it tests the lookup.
    conversation = fixture.with_name("nulls_order_messaging_conversation_boundary") / "org.tsv"
    with conversation.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            observation = json.loads(row["observation"])
            if observation.get("exceptionType") != "System.QueryException":
                continue
            if observation.get("exceptionMessage", "").startswith("No such column 'ConversationId' on entity 'MessagingSession'."):
                maps["messagingsession"][row["api"]]["conversationid"]["dynamicQuery"] = False
    # These queries name the root directly, including when global describe
    # omits it. Store the object result separately from field membership.
    catalog = fixture.with_name("standard_catalog_additions")
    queries = (catalog / "source/L2DriftCapacity.cls.txt").read_text()
    roots = set(re.findall(r"\bFROM\s+(\w+)", queries))
    root, = roots
    with (catalog / "capacity.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            result = row["outcome"].split("Q|", 1)[1].split("\\n")
            answers = [line.split("=", 1)[1] for line in result]
            if all(value == f"System.QueryException sObject type '{root}' is not supported." for value in answers):
                available = False
            elif all(value.startswith("ok ") for value in answers):
                available = True
            else:
                raise ValueError(f"inconsistent query results for {root} at {row['api']}")
            maps[root.lower()][row["api"]][""] = {"dynamicQuery": available}
    return maps


def pack_system_mode_lookup_queries():
    """Saved Apex object availability and direct null-filter lookup resolution."""
    path = ROOT / "internal/apextest/testdata/conformance/nulls_order_existing_lookup/org.tsv"
    objects, filters = {}, {}
    with path.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            obj, field, api = row["object"], row["field"], row["api"]
            skip = json.loads(row["observation"]).get("skip")
            absent = skip == f"EXC System.QueryException: sObject type '{obj}' is not supported."
            versions = objects.setdefault(obj.lower(), {})
            if versions.setdefault(api, not absent) != (not absent):
                raise ValueError(f"inconsistent object availability: {row}")
            if absent:
                continue  # The query never resolved the field.
            if skip is None or skip == "no existing null/non-null pair":
                outcome = {"available": True}
            elif skip.startswith(f"EXC System.QueryException: No such column '{field}' on entity '{obj}'."):
                outcome = {"available": False}
            elif skip.startswith("EXC System.ExternalObjectException: "):
                outcome = {"externalError": skip.removeprefix("EXC System.ExternalObjectException: ")}
            elif skip == f"EXC System.QueryException: field '{field}' can not be filtered in a query call":
                continue  # The catalog's filterable facet supplies this diagnostic.
            else:
                raise ValueError(f"unclassified lookup query observation: {row}")
            filters.setdefault(obj.lower(), {}).setdefault(api, {})[field.lower()] = outcome
    return {obj: versions for obj, versions in objects.items() if False in versions.values()}, filters


def checked_window():
    """The original REST catalog window, through the latest supported version."""
    # Match the original REST catalog window, independent of Apex source policy.
    floor = 50
    support = (ROOT / "internal/apexversion/support_generated.go").read_text()
    majors = [int(major) for major in re.findall(r'"(\d+)\.0"', support)]
    if not majors:
        raise ValueError("no SupportedSourceAPIVersions entries")
    return floor, max(majors)


def pack_auth_provider_query_capture():
    """Read matching count and locator membership for each captured API."""
    path = ROOT / "internal/apextest/testdata/conformance/authprovider_version_grid/org.tsv"
    fields = ("FlowDefaultAccountId", "FlowDefaultProfileId")
    membership = {field: {} for field in fields}
    with path.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            api = row["source_api"]
            observations = json.loads(row["observation"])
            for field in fields:
                count = observations[f"{field}/count"]
                locator = observations[f"{field}/locator"]
                if count != locator or api in membership[field]:
                    raise ValueError(f"inconsistent AuthProvider query capture: {field} {api}")
                if count != "ok" and not count.startswith(f"System.QueryException: No such column '{field}' on entity 'AuthProvider'."):
                    raise ValueError(f"unexpected AuthProvider query capture: {field} {api}")
                membership[field][api] = count == "ok"
    expected = {f"{major}.0" for major in range(50, 69)}
    if any(set(versions) != expected for versions in membership.values()):
        raise ValueError("incomplete AuthProvider query capture")
    return membership


def pack_knowledge_capture():
    """Pack the Knowledge describe/SOQL rows as per-field window membership.

    Every field's rows must be constant on each side of one boundary B: all
    captured APIs below B absent, all at or above B present, with B-1 and B
    themselves captured (the every-version rule pins both sides). Query rows,
    where the capture has them, must agree with the derived boundary. The
    emitted membership covers every version of the checked window, so no
    intermediate version can fall through to the unversioned catalog answer.
    """
    floor, until = checked_window()
    span = tuple(f"{n}.0" for n in range(floor, until + 1))
    described = {}
    queried = {}
    with (KNOWLEDGE / "org.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            obj, field = row["case"].split(".", 1)
            if row["route"] == "describe":
                if row["result"] not in ("true", "false"):
                    raise ValueError(f"invalid knowledge describe row: {row}")
                apis = described.setdefault((obj, field), {})
                if row["api"] in apis:
                    raise ValueError(f"repeated knowledge describe row: {row}")
                apis[row["api"]] = row["result"] == "true"
            elif row["route"] == "soql":
                queried.setdefault((obj, field), {})[row["api"]] = row["result"]
            else:
                raise ValueError(f"unrecognized knowledge route: {row}")
    if not described:
        raise ValueError("no knowledge describe rows")
    versions = {}
    for (obj, field), apis in described.items():
        present = sorted(int(float(api)) for api, value in apis.items() if value)
        absent = sorted(int(float(api)) for api, value in apis.items() if not value)
        if not present or not absent:
            raise ValueError(f"knowledge rows lack one side of the boundary: {obj}.{field}")
        boundary = present[0]
        if boundary <= floor:
            raise ValueError(f"knowledge boundary at or below the window floor: {obj}.{field}")
        if absent[-1] != boundary - 1:
            raise ValueError(f"knowledge capture lacks the B-1 side: {obj}.{field}")
        if any(major >= boundary for major in absent) or any(major < boundary for major in present):
            raise ValueError(f"knowledge membership is not constant per side: {obj}.{field}")
        versions.setdefault(obj, {})[field] = {api: int(float(api)) >= boundary for api in span}
        for api, result in queried.get((obj, field), {}).items():
            major = int(float(api))
            message = f"No such column '{field}' on entity '{obj}'"
            if major < boundary and not result.startswith("ERROR|" + message):
                raise ValueError(f"knowledge query disagrees with the boundary: {obj}.{field} {api}")
            if major >= boundary and result != "OK|ROWS=0":
                raise ValueError(f"knowledge query disagrees with the boundary: {obj}.{field} {api}")
    return versions


def pack_messaging_capture():
    """Pack the messaging campaign presence rows into bundle sections."""
    membership = messaging_route_pairs("versions.tsv")
    api68 = messaging_route_pairs("api68.tsv")
    for api in api68:
        if api in membership:
            raise ValueError(f"repeated messaging membership capture: {api}")
    membership.update(api68)
    for row in messaging_rows("rest-versions.tsv"):
        if row["result"] not in ("absent", "present"):
            raise ValueError(f"invalid messaging REST row: {row}")
        present = row["result"] == "present"
        if row["api"] in membership and membership[row["api"]] != present:
            raise ValueError(f"messaging REST membership disagrees: {row['api']}")
        membership[row["api"]] = present

    custom = {}

    def record_custom(field, route, accepted):
        if not field.endswith("__c"):
            return  # The standard-shaped control probe is not a custom field.
        routes = custom.setdefault(field, {})
        if route in routes and routes[route] != accepted:
            raise ValueError(f"messaging custom routes differ: {field} {route}")
        routes[route] = accepted

    def record_custom_named(project, case, api, result):
        if result not in ("accept", "reject"):
            raise ValueError(f"invalid messaging named row: {project} {case} {api}")
        field = messaging_fixture_field(project, case, api)
        accepted = result == "accept"
        if accepted != (field in messaging_declared_fields(project)):
            raise ValueError(f"messaging named route disagrees with deployment: {project} {case} {api}")
        record_custom(field, "named", accepted)

    named_cases = {}
    for row in messaging_rows("custom-fields.tsv"):
        named_cases[row["case"]] = messaging_fixture_field("custom-project", row["case"], row["api"])
        record_custom_named("custom-project", row["case"], row["api"], row["result"])
    for filename, project in (("custom-adjacent.tsv", "custom-adjacent-project"),
                              ("custom-versions.tsv", "custom-versions-project")):
        for row in messaging_rows(filename):
            if row["route"] not in ("named", "anonymous") or row["result"] not in ("accept", "reject"):
                raise ValueError(f"invalid messaging custom route: {row}")
            if row["route"] == "named":
                record_custom_named(project, row["case"], row["api"], row["result"])
            else:
                record_custom(messaging_fixture_field(project, row["case"], row["api"]),
                              "anonymous", row["result"] == "accept")
    for row in messaging_rows("custom-anonymous.tsv"):
        marker = "Variable does not exist: "
        at = row["problem"].find(marker)
        if at < 0:
            raise ValueError(f"unrecognized messaging anonymous probe: {row}")
        field = row["problem"][at + len(marker):].strip()
        if not field.endswith("__c"):
            continue  # The standard-shaped control probe is not a custom field.
        if field != named_cases.get(row["case"], field):
            raise ValueError(f"messaging anonymous probe disagrees with named capture: {row}")
        if row["result"] not in ("accept", "reject"):
            raise ValueError(f"invalid messaging anonymous row: {row}")
        record_custom(field, "anonymous", row["result"] == "accept")

    query = {}
    for filename in ("routes.tsv", "query-versions.tsv"):
        for row in messaging_rows(filename):
            api = row["api"]
            if api not in membership:
                raise ValueError(f"uncaptured messaging route API: {api}")
            if row["route"] == "named-valid":
                if (row["result"] == "accept") != membership[api]:
                    raise ValueError(f"messaging named-valid route disagrees: {api}")
            elif row["route"] == "named-invalid":
                record_custom_named("routes-project", "Invalid", api, row["result"])
            elif row["route"] == "anonymous":
                if (row["result"] == "success") != membership[api]:
                    raise ValueError(f"messaging anonymous route disagrees: {api}")
            elif row["route"] == "dynamic-query":
                allowed = row["result"] == "success"
                if api in query and query[api] != allowed:
                    raise ValueError(f"messaging dynamic-query rows differ: {api}")
                query[api] = allowed
            elif row["route"] == "static-query":
                if (row["result"] == "accept") != membership[api]:
                    raise ValueError(f"messaging static-query route disagrees: {api}")
            elif row["route"] == "rest-describe":
                if (row["result"] == "present") != membership[api]:
                    raise ValueError(f"messaging REST route disagrees: {api}")
            else:
                raise ValueError(f"unrecognized messaging route: {row}")

    facets = {}
    for row in messaging_rows("facets.tsv"):
        if row["api"] in facets:
            raise ValueError(f"repeated messaging facets: {row['api']}")
        facets[row["api"]] = normalize_captured_facets(json.loads(row["facets"]))
    captured = []
    for api in sorted(facets):
        facet = facets[api]
        duplicate = False
        for existing in captured:
            if existing["name"] != facet["name"]:
                continue
            if existing != facet:
                raise ValueError(f"messaging facets differ across captured APIs: {facet['name']}")
            duplicate = True
        if not duplicate:
            captured.append(facet)
    for row in messaging_rows("facets-istest.tsv"):
        if facets.get(row["api"]) != normalize_captured_facets(json.loads(row["facets"])):
            raise ValueError(f"messaging istest facets differ: {row['api']}")

    for field, routes in custom.items():
        if set(routes) != {"anonymous", "named"}:
            raise ValueError(f"incomplete messaging custom routes: {field}")
    field = messaging_fixture_field("routes-project", "Valid", "62.0")
    if {facet["name"] for facet in captured} != {field}:
        raise ValueError(f"messaging facets disagree with the captured field: {field}")
    if not set(APIS) <= set(membership):
        raise ValueError(f"incomplete messaging membership matrix: {sorted(set(APIS) - set(membership))}")
    return ({MESSAGING_OBJECT: {field: membership}},
            {MESSAGING_OBJECT: {field: query}},
            {MESSAGING_OBJECT: captured},
            {MESSAGING_OBJECT: custom})


def merge_feature_field_versions(versions):
    """Add the per-API membership of the feature-enabled catalog fields.

    internal/storage/testdata/standard_feature_fields/feature_fields.tsv lists
    each field with a bit per API version 50.0 to 68.0 (1 when an org that has
    the field's feature described it at that API).
    """
    import csv
    path = ROOT / "internal/storage/testdata/standard_feature_fields/feature_fields.tsv"
    if not path.exists():
        return
    apis = [f"{v}.0" for v in range(50, 69)]
    with path.open() as handle:
        for row in csv.DictReader(handle, delimiter="\t"):
            bits = row["versions"]
            if len(bits) != len(apis):
                raise ValueError(f"{row['object']}.{row['field']}: bad version bits")
            fields = versions.setdefault(row["object"], {})
            if row["field"] in fields:
                raise ValueError(f"repeated versioned field: {row['object']}.{row['field']}")
            fields[row["field"]] = {api: bit == "1" for api, bit in zip(apis, bits)}


def pack_gzip(payload):
    target = io.BytesIO()
    with gzip.GzipFile(filename="", mode="wb", fileobj=target, mtime=0) as stream:
        stream.write(payload)
    return target.getvalue()


def rest_catalog_definition(describe):
    # Storage resolves the object, its fields, and installed project overrides.
    # Keep REST-only facets alongside those declarations, including explicit nulls.
    modeled = {"name", "label", "labelPlural", "keyPrefix", "searchable", "fields",
               "childRelationships", "recordTypeInfos"}
    result = {key: describe[key] for key in modeled if key != "fields"}
    result["attributes"] = {key: value for key, value in describe.items() if key not in modeled}
    # Only these properties feed the typed storage field declaration.
    declaration_keys = (
        "name", "label", "type", "length", "precision", "scale", "calculated", "defaultValue",
        "defaultValueFormula", "compoundFieldName", "nillable", "defaultedOnCreate", "createable",
        "updateable", "filterable", "groupable", "sortable", "aggregatable", "permissionable",
        "deprecatedAndHidden", "externalId", "unique", "encrypted", "caseSensitive", "idLookup",
        "referenceTo", "relationshipName", "restrictedPicklist",
    )
    traits = (
        "aiPredictionField", "autoNumber", "byteLength", "calculatedFormula", "cascadeDelete",
        "controllerName", "defaultValue", "defaultValueFormula", "dependentPicklist", "digits", "displayLocationInDecimal",
        "extraTypeInfo", "formulaTreatNullNumberAsZero", "highScaleNumber", "inlineHelpText",
        "mask", "maskType", "nameField", "namePointing", "polymorphicForeignKey", "queryByDistance",
        "relationshipOrder", "restrictedDelete", "searchPrefilterable", "soapType", "writeRequiresMasterRead",
    )
    result["fields"] = []
    result["fieldTraits"] = {}
    result["picklistFacets"] = {}
    for field in describe["fields"]:
        name = field["name"]
        declaration = {key: field[key] for key in declaration_keys if key in field}
        result["fields"].append(declaration)
        result["fieldTraits"][name] = {key: field[key] for key in traits if key in field}
        choices = field["picklistValues"]
        if choices:
            declaration["picklistValues"] = [
                {key: choice[key] for key in ("value", "label", "active", "defaultValue")} for choice in choices
            ]
        # Values can repeat under different controlling choices. Keep their native
        # order and nullable labels when the picklist has these REST-only facets.
        if any(choice["validFor"] is not None or choice["label"] is None for choice in choices):
            result["picklistFacets"][name] = [
                {key: choice[key] for key in ("value", "label", "validFor")} for choice in choices
            ]
    return result


def rest_discovery_catalogs():
    # P0 and PU captured every advertised standard object. P11 captured the
    # additional objects and the case-table describes. Keep direct request
    # status separate from membership in its complete global inventory.
    # The direct routes supported independently of the installed schema need
    # their versioned fields and relationships as well as their global entry.
    direct_objects = {
        "Organization", "FinanceTransaction", "OutgoingEmail", "OutgoingEmailRelation",
        "AssignedResource", "WorkType", "PrivacyRTBFRequest", "WorkBadgeDefinition",
        "EntitlementTemplate", "ProductServiceCampaign", "RecordsetFilterCriteriaRule",
        "OutboundEngmtContentRsrc",
    }
    inventories = {}
    for major in (62, 67):
        api = f"{major}.0"
        baseline = {}
        for profile in ("P0", "P11", "PU"):
            direct = {"Organization"} if profile == "P11" else direct_objects
            if profile == "PU":
                direct = direct | {"Opportunity"}
            root = CAPTURE.parent / profile / f"api{major}" / "default"
            with gzip.open(root / "describes.json.gz", "rt") as source:
                describes = json.load(source)["describes"]
            summaries = {name: (obj["label"], obj["keyPrefix"] or "")
                         for name, obj in describes.items()}
            if profile == "P0":
                baseline = summaries
            statuses = {row["object"]: row["status"] for row in json.loads((root / "status.json").read_text())}
            listed = set(json.loads((root / "global.json").read_text())["objects"])
            entries = {}
            for name in sorted(listed | statuses.keys()):
                entry = {}
                if name in listed:
                    label, prefix = summaries[name] if name in summaries else baseline[name]
                    entry["label"] = label
                    if prefix:
                        entry["prefix"] = prefix
                if name in statuses:
                    entry["status"] = statuses[name]
                if name in direct and name in describes:
                    entry["describe"] = rest_catalog_definition(describes[name])
                    if profile == "PU" and name == "Opportunity":
                        with gzip.open(root.parent / "granted/describes.json.gz", "rt") as source:
                            granted = json.load(source)["describes"][name]
                        entry["describe"]["grantedFields"] = {
                            "ContractId": next(field for field in granted["fields"] if field["name"] == "ContractId")
                        }
                entries[name] = entry
            inventories[f"{profile}/{api}"] = entries
    return inventories


def rest_field_facets():
    # These are field facets for installed objects. Keep them separate from
    # discovery entries, which can supply whole describes for uninstalled objects.
    scalar = ("type", "length", "extraTypeInfo", "nameField", "namePointing", "filterable", "sortable")
    files = {"ContentDocumentLink": "LinkedEntityId", "ContentVersion": "FirstPublishLocationId"}
    output = {}
    for profile in ("P0", "P2"):
        for api in (62, 67):
            path = CAPTURE.parent / profile / f"api{api}" / "default" / "describes.json.gz"
            with gzip.open(path, "rt") as source:
                describes = json.load(source)["describes"]

            def add(object_name, fields, facets, reference_targets=False):
                rows = output.setdefault(object_name.lower(), {}).setdefault(f"{profile}/{api}.0", {})
                for field in fields:
                    row = {"scalars": {facet: field[facet] for facet in facets}}
                    if reference_targets:
                        row["referenceTo"] = field["referenceTo"]
                    rows[field["name"]] = row

            account = describes["Account"]["fields"]
            if profile == "P2":
                add("Account", [f for f in account if f["name"] in ("FirstName", "LastName")], scalar)
                continue
            add("Account", account, scalar)
            for object_name, field_name in {"Order": "Id", "Contact": "Email",
                                            "AssetStatePeriodAttribute": "AttributeValue", **files}.items():
                fields = [f for f in describes[object_name]["fields"] if f["name"] == field_name]
                if len(fields) != 1:
                    raise ValueError(f"missing or duplicate {object_name}.{field_name} in {profile}/api{api}")
                facets = scalar
                if object_name in files:
                    facets += ("searchPrefilterable",)
                add(object_name, fields, facets, reference_targets=object_name in files and api == 62)
            add("ApptBundleConfig", [f for f in describes["ApptBundleConfig"]["fields"]
                                     if f["type"] in ("picklist", "multipicklist")], ("type",))
    return output


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--check", action="store_true", help="verify output without writing")
    args = parser.parse_args()
    objects = {}
    for profile in PROFILES:
        old = json.loads((CAPTURE / f"{profile}-62.0.json").read_text())
        new = json.loads((CAPTURE / f"{profile}-67.0.json").read_text())
        for name, item in new.items():
            if item is None:
                continue
            if name in objects or old.get(name) is None:
                raise ValueError(f"missing or repeated native object {name}")
            for field in item["fields"]:
                field["type"] = {"integer": "int"}.get(field["type"].lower(), field["type"].lower())
            objects[name] = item
    versions = {}
    routes = {}
    version_classes = {}
    with (CAPTURE / "org.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            if row["profile"] not in VERSION_BISECTS:
                continue
            if row["route"] not in ("anonymous", "istest"):
                continue
            obj, field = row["case"].split(".", 1)
            klass = {"authflow-bisect": "authflow", "reg-bisect": "regulatory"}.get(row["profile"], "feature")
            if version_classes.setdefault(obj, klass) != klass:
                raise ValueError(f"version capture class mismatch: {obj}")
            key = (obj, field, row["api"])
            pair = routes.setdefault(key, {})
            if row["route"] in pair or row["result"] not in ("true", "false"):
                raise ValueError(f"duplicate or invalid native field row: {key}")
            pair[row["route"]] = row["result"] == "true"
    for (obj, field, api), pair in routes.items():
        if set(pair) != {"anonymous", "istest"} or pair["anonymous"] != pair["istest"]:
            raise ValueError(f"native routes differ: {obj}.{field} {api}")
        versions.setdefault(obj, {}).setdefault(field, {})[api] = pair["anonymous"]
    authflow_cases = json.loads((CAPTURE / "version-bisect" / "authflow-cases.json").read_text())
    for obj in authflow_cases:
        if obj not in versions:
            raise ValueError(f"auth flow case without native rows: {obj}")
    for obj, fields in versions.items():
        if version_classes[obj] == "authflow":
            if sorted(fields) != sorted(authflow_cases.get(obj, [])):
                raise ValueError(f"auth flow case list mismatch: {obj}")
            for field, apis in fields.items():
                if set(apis) != set(AUTHFLOW_APIS):
                    raise ValueError(f"incomplete native field matrix: {obj}.{field}")
            continue
        if obj not in objects:
            raise ValueError(f"version field without native object: {obj}")
        expected_apis = {"50.0"} if version_classes[obj] == "regulatory" else set(APIS)
        for field, apis in fields.items():
            if set(apis) != expected_apis or field not in {f["name"] for f in objects[obj]["fields"]}:
                raise ValueError(f"incomplete native field matrix: {obj}.{field}")
    history = ROOT / "internal/apextest/testdata/conformance/auth_flow_default_direct_fields/historical/org.tsv"
    with history.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            prefix = "Variable does not exist: "
            if not row["diagnostic"].startswith(prefix):
                raise ValueError(f"invalid historical AuthProvider diagnostic: {row}")
            field = row["diagnostic"][len(prefix):]
            apis = versions["AuthProvider"][field]
            if apis.get(row["api"], False):
                raise ValueError(f"conflicting AuthProvider membership: {row}")
            apis[row["api"]] = False
    named62 = json.loads((CAPTURE / "named-shapes/doc-named-facets-62.0.json").read_text())
    named67 = json.loads((CAPTURE / "named-shapes/doc-named-facets-67.0.json").read_text())
    if named62 != named67:
        raise ValueError("named-only field facets differ at captured endpoints")
    named_only = {}
    for field in named67:
        field = dict(field)
        obj = field.pop("object")
        name = field["name"]
        if obj not in objects or name in {f["name"] for f in objects[obj]["fields"]}:
            raise ValueError(f"invalid named-only field {obj}.{name}")
        field["type"] = {"integer": "int"}.get(field["type"].lower(), field["type"].lower())
        objects[obj]["fields"].append(field)
        named_only.setdefault(obj, []).append(name)
    query_routes = {}
    with (CAPTURE / "org.tsv").open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            if row["profile"] != "docgen-isolated":
                continue
            if row["route"] == "istest" and row["case"].endswith("-query"):
                obj, field = row["case"][:-len("-query")].split(".", 1)
                query_routes.setdefault((obj, field, row["api"]), {})["endpoint"] = row["result"] == "accepted"
            elif row["route"] in ("named-static-query", "named-dynamic-query"):
                obj, field = row["case"].split(".", 1)
                query_routes.setdefault((obj, field, row["api"]), {})[row["route"]] = row["result"] == "accepted"
    named_queries = {}
    for (obj, field, api), routes in query_routes.items():
        required = {"endpoint"} if api in ("62.0", "67.0") else {"named-static-query", "named-dynamic-query"}
        if set(routes) != required or len(set(routes.values())) != 1:
            raise ValueError(f"incomplete named query controls: {obj}.{field} {api}")
        named_queries.setdefault(obj, {}).setdefault(field, {})[api] = next(iter(routes.values()))
    for obj, fields in named_only.items():
        for field in fields:
            if set(named_queries.get(obj, {}).get(field, {})) != set(APIS):
                raise ValueError(f"incomplete named query matrix: {obj}.{field}")
    # Only promote fields with matching captured static and dynamic rejection
    # at the accessible API boundary; describe facets alone are not an Apex rule.
    readonly = {}
    with (CAPTURE / "org.tsv").open(newline="") as source:
        rows = list(csv.DictReader(source, delimiter="\t"))
    for row in rows:
        if row["profile"] != "gift-readonly" or row["api"] != "67.0" or row["route"] != "anonymous" or not row["result"].endswith(" is not editable"):
            continue
        obj, field, operation = row["case"].split(".")
        if operation != "put":
            raise ValueError(f"unexpected read-only operation: {obj}.{field}")
        for route in ("anonymous", "istest"):
            if not any(r["api"] == "67.0" and r["route"] == route and r["profile"] == "gift-full-write" and r["case"] == obj + "." + field and r["result"] == "rejected" for r in rows):
                raise ValueError(f"missing static read-only control: {obj}.{field} {route}")
            if not any(r["api"] == "67.0" and r["route"] == route and r["profile"] == "gift-readonly" and r["case"] == row["case"] and r["result"].endswith(" is not editable") for r in rows):
                raise ValueError(f"missing dynamic read-only control: {obj}.{field} {route}")
        readonly.setdefault(obj, []).append(field)
    messaging_versions, query_versions, describe_facets, custom_field_routes = pack_messaging_capture()
    query_versions["AuthProvider"] = pack_auth_provider_query_capture()
    for obj, fields in messaging_versions.items():
        if obj in versions:
            raise ValueError(f"repeated versioned native object: {obj}")
        for field, apis in fields.items():
            if field not in {facet["name"] for facet in describe_facets[obj]}:
                raise ValueError(f"messaging version field without captured facets: {obj}.{field}")
    versions.update(messaging_versions)
    # The saved, locale-overridden probe establishes the lookup presence
    # boundary. Take the object and field facets from the owned API 67
    # Developer describe rather than inventing attributes.
    outbound = ROOT / "internal/apextest/testdata/conformance/nulls_order_outbound_resource/locale-describe/org.tsv"
    with outbound.open(newline="") as source:
        for row in csv.DictReader(source, delimiter="\t"):
            versions.setdefault(row["object"], {}).setdefault(row["field"], {})[row["api"]] = row["present"] == "true"
    developer = ROOT / "internal/apextest/testdata/conformance/standard_describe_profiles/P0/api67/default/describes.json.gz"
    with gzip.open(developer, "rt") as source:
        captures = json.load(source)["describes"]
    outbound_object = captures["OutboundEngmtContentRsrc"]
    objects["OutboundEngmtContentRsrc"] = outbound_object
    rest_versions = pack_knowledge_capture()
    merge_feature_field_versions(rest_versions)
    apex_schema_capture, apex_source_versions = pack_apex_schema_capture()
    merge_configured_apex_field_versions(apex_source_versions)
    apex_orders, apex_supplements, apex_catalog_fields = pack_apex_describe_order()
    system_objects, lookup_filters = pack_system_mode_lookup_queries()
    feed_targets, create_denied = pack_feed_parent_targets()
    payload = json.dumps({"savedDeveloperFieldDetails": pack_saved_developer_field_details(),
                          "restFieldFacets": rest_field_facets(),
                          "feedParentTargets": feed_targets, "savedObjectCreateDenied": create_denied,
                          "apexSchema": apex_schema_capture, "apexSourceFieldVersions": apex_source_versions,
                          "apexDescribeFieldMaps": apex_orders, "apexDescribeSupplements": apex_supplements,
                          "messagingLookupSchema": pack_messaging_lookup_schema(apex_supplements),
                          "apexSystemModeQueryObjectVersions": system_objects, "apexSystemModeLookupFilters": lookup_filters,
                          "readOnly": readonly, "objects": objects, "fieldVersions": versions, "restFieldVersions": rest_versions,
                          "namedOnly": named_only, "namedQueryVersions": named_queries,
                          "queryVersions": query_versions, "describeFacets": describe_facets,
                          "customFieldRoutes": custom_field_routes},
                          sort_keys=True, separators=(",", ":")).encode()
    data = pack_gzip(payload)
    rest_data = pack_gzip(json.dumps(rest_discovery_catalogs(), sort_keys=True, separators=(",", ":")).encode())
    catalog_data = pack_gzip(json.dumps(apex_catalog_fields, sort_keys=True, separators=(",", ":")).encode())
    if args.check:
        if not OUTPUT.exists() or OUTPUT.read_bytes() != data:
            raise SystemExit("feature describe sidecar is out of date")
        if not CATALOG_FIELDS_OUTPUT.exists() or CATALOG_FIELDS_OUTPUT.read_bytes() != catalog_data:
            raise SystemExit("Apex describe catalog field sidecar is out of date")
        if not REST_CATALOGS_OUTPUT.exists() or REST_CATALOGS_OUTPUT.read_bytes() != rest_data:
            raise SystemExit("REST discovery catalog sidecar is out of date")
        print("feature describe sidecar is up to date")
    else:
        OUTPUT.write_bytes(data)
        REST_CATALOGS_OUTPUT.write_bytes(rest_data)
        CATALOG_FIELDS_OUTPUT.write_bytes(catalog_data)
        print(f"wrote {len(objects)} captured objects, {sum(map(len, versions.values()))} versioned fields and {sum(map(len, custom_field_routes.values()))} custom-field routes")


if __name__ == "__main__":
    main()
