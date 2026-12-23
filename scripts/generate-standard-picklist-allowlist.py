#!/usr/bin/env python3
"""Rebuild the reviewed public standard-picklist value allowlist."""
import argparse
import csv
import gzip
import io
import json
import re
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parents[1]
PUBLIC = 'a recorded revision:internal/storage/standard_describe_catalog.json.gz'
OUTPUT = ROOT / 'internal/storage/testdata/standard_picklist_values.json.gz'
NATIVE = ROOT / 'internal/apextest/testdata/conformance/standard_describe_api68_drift/P0-field-access/org.tsv'
# These separately reviewed additions and their provenance are documented next
# to the output in standard_picklist_values.md.
REVIEWED = {
    'Channel Partner / Reseller', 'Customer - Channel', 'Customer - Direct',
    'Installation Partner', 'Technology Partner',
    'Existing Customer - Downgrade', 'Existing Customer - Replacement',
    'Existing Customer - Upgrade', 'New Customer', 'Partner Referral',
    'Phone Inquiry', 'Purchased List',
    'BetweenShifts', 'BreakTime', 'DriveTime', 'IdleTime', 'MandatoryBreakTime', 'MealTime',
    'MeetingTime', 'OtherAuto', 'OtherManual', 'SpreadTime', 'UnpaidVacation', 'WorkTime',
}


# The allowlist holds public standard values only. The glade-tools sanitizer rejects
# custom entities (a known custom suffix, or two namespace separators) and the
# repository must not carry them or the catalog's missing-label placeholder.
CUSTOM_SUFFIX = re.compile(r'__(?:c|e|mdt|x|kav|b|r|s|share|history|feed|tag|ka|pe|changeevent|viewstat|votestat)$', re.I)


def standard_value(value):
    return not (CUSTOM_SUFFIX.search(value) or value.count('__') >= 2 or 'MISSING LABEL' in value)


def encode(values):
    data = (json.dumps(sorted(values, key=lambda value: value.encode('utf-8')), ensure_ascii=False, separators=(',', ':')) + '\n').encode()
    buffer = io.BytesIO()
    with gzip.GzipFile(fileobj=buffer, mode='wb', filename='', mtime=0) as stream:
        stream.write(data)
    return buffer.getvalue()


def refilter():
    """Drop custom-entity and placeholder values from the existing output.

    The recorded public revision that generate() reads is not available in every
    checkout, so the filter can also be applied to the checked-in file directly.
    """
    values = json.loads(gzip.decompress(OUTPUT.read_bytes()))
    kept = [value for value in values if standard_value(value)]
    return encode(kept), [value for value in values if not standard_value(value)]


def generate():
    source = subprocess.run(['git', '-C', str(ROOT), 'show', PUBLIC], check=True, capture_output=True).stdout
    describes = json.loads(gzip.decompress(source))['describes']
    values = set(REVIEWED)
    for obj in describes.values():
        for field in obj.get('fields', []):
            for entry in field.get('picklistValues', []):
                value = entry.get('value')
                if value and not value.endswith(('__c', '__e', '__mdt', '__x')):
                    values.add(value)
    with NATIVE.open(newline='') as stream:
        rows = [row for row in csv.DictReader(stream, delimiter='\t') if row['api'] == '68.0' and row['context'] == 'explicitgrant' and row['route'] == 'named' and row['case'] == 'ShiftAllocationRequest.RequestType.picklist']
    if len(rows) != 1:
        raise ValueError('expected one independently captured picklist observation')
    entries = json.loads(rows[0]['observation'])
    if entries != [{'active': True, 'defaultValue': False, 'label': 'Pick Up', 'value': 'Pickup'}]:
        raise ValueError('captured entry changed; review its public provenance before adding it')
    values.add(entries[0]['value'])
    return encode({value for value in values if standard_value(value)})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check', action='store_true')
    parser.add_argument('--refilter', action='store_true', help='drop custom-entity and placeholder values from the existing output')
    args = parser.parse_args()
    if args.refilter:
        data, removed = refilter()
        OUTPUT.write_bytes(data)
        print('removed %d values: %s' % (len(removed), json.dumps(removed, ensure_ascii=False)))
        return
    result = generate()
    if args.check:
        if OUTPUT.read_bytes() != result:
            raise SystemExit('standard picklist allowlist differs')
        print('standard picklist allowlist verified')
    else:
        OUTPUT.write_bytes(result)
        print('standard picklist allowlist generated')


if __name__ == '__main__':
    main()
